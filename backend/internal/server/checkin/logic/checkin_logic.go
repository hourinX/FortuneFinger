package logic

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	sysconfig "fortunefinger/backend/internal/biz/sys-config"
	"fortunefinger/backend/internal/model"
	"fortunefinger/backend/internal/pkg/constant"
	"fortunefinger/backend/internal/pkg/errorx"
	"fortunefinger/backend/internal/repository"
	"fortunefinger/backend/internal/server/checkin/types"
	"fortunefinger/backend/internal/svc"

	qrcode "github.com/skip2/go-qrcode"
	"go.uber.org/zap"
)

const (
	checkinConfigCode      = "sign"
	checkinQRCodeLifetime  = 30 * time.Second
	checkinSessionLifetime = 5 * time.Minute

	checkinDecisionPending  uint8 = 0
	checkinDecisionAllow    uint8 = 1
	checkinDecisionVerify   uint8 = 2
	checkinDecisionReject   uint8 = 3
	checkinDecisionVerified uint8 = 4
)

type CheckinLogic interface {
	GetCheckinTemplate(ctx context.Context, req *types.GetCheckinTemplateReq) (*types.GetCheckinTemplateResp, error)
	GetCheckinState(ctx context.Context, req *types.GetCheckinStateReq) (*types.GetCheckinStateResp, error)
	GetCheckinQRCode(ctx context.Context, req *types.GetCheckinQRCodeReq) (*types.GetCheckinQRCodeResp, error)
	CreateCheckinSession(ctx context.Context, req *types.CreateCheckinSessionReq) (*types.CreateCheckinSessionResp, error)
	SubmitCheckin(ctx context.Context, req *types.SubmitCheckinReq, ip string) error
	PrecheckCheckin(ctx context.Context, req *types.PrecheckCheckinReq) (*types.PrecheckCheckinResp, error)
}

type checkinLogic struct {
	svcCtx          *svc.ServiceContext
	configService   *sysconfig.Service
	activityRepo    repository.LotteryActivityRepository
	orgRepo         repository.OrgRepository
	storageRepo     repository.StorageRepository
	checkinRepo     repository.CheckinRepository
	fingerprintRepo repository.CheckinFingerprintRepository
}

func NewCheckinLogic(svcCtx *svc.ServiceContext) CheckinLogic {
	return &checkinLogic{
		svcCtx:          svcCtx,
		configService:   sysconfig.NewService(svcCtx),
		activityRepo:    repository.NewLotteryActivityRepository(svcCtx.GormDB, svcCtx.Snowflake),
		orgRepo:         repository.NewOrgRepository(svcCtx.GormDB, svcCtx.Snowflake),
		storageRepo:     repository.NewStorageRepository(svcCtx.GormDB, svcCtx.Snowflake),
		checkinRepo:     repository.NewCheckinRepository(svcCtx.GormDB, svcCtx.Snowflake),
		fingerprintRepo: repository.NewCheckinFingerprintRepository(svcCtx.GormDB, svcCtx.Snowflake),
	}
}

func (l *checkinLogic) GetCheckinTemplate(ctx context.Context, req *types.GetCheckinTemplateReq) (*types.GetCheckinTemplateResp, error) {
	activity, err := l.activityRepo.FindByCode(ctx, req.Code)
	if err != nil {
		return nil, err
	}
	if activity == nil {
		return nil, errorx.New(errorx.NotFound, "抽奖活动不存在")
	}
	return &types.GetCheckinTemplateResp{Template: activity.CheckinTemplate}, nil
}

func (l *checkinLogic) GetCheckinState(ctx context.Context, req *types.GetCheckinStateReq) (*types.GetCheckinStateResp, error) {
	activity, err := l.activityRepo.FindByCode(ctx, req.Code)
	if err != nil {
		return nil, err
	}
	if activity == nil {
		return nil, errorx.New(errorx.NotFound, "抽奖活动不存在")
	}
	if !activity.ActivityEndTime.After(activity.ActivityStartTime) {
		return nil, errorx.New(errorx.InvalidParameter, "活动结束时间必须晚于活动开始时间")
	}
	startTime := activity.CheckinStartTime
	endTime := activity.CheckinEndTime
	if !endTime.After(startTime) {
		return nil, errorx.New(errorx.InvalidParameter, "签到截止时间必须晚于允许开始签到时间")
	}
	config, err := l.loadCheckinConfig(ctx)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	clock := time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute(), now.Second(), 0, time.UTC)
	status := "pending"
	if !clock.Before(startTime) && clock.Before(endTime) {
		status = "active"
	} else if !clock.Before(endTime) {
		status = "ended"
	}
	var total *uint64
	if config.Mode == 2 {
		count := uint64(0)
		total = &count
	}
	checkedIn, err := l.checkinRepo.CountByActivity(ctx, activity.ID)
	if err != nil {
		return nil, err
	}

	return &types.GetCheckinStateResp{
		Status:                status,
		ServerTime:            clock.Format(time.RFC3339),
		ActivityStartTime:     activity.ActivityStartTime.Format(time.RFC3339),
		ActivityEndTime:       activity.ActivityEndTime.Format(time.RFC3339),
		ActivityEndsInSeconds: int64(activity.ActivityEndTime.Sub(clock).Seconds()),
		CheckinStartTime:      startTime.Format(time.RFC3339),
		CheckinEndTime:        endTime.Format(time.RFC3339),
		CheckedIn:             uint64(checkedIn),
		Total:                 total,
	}, nil
}

func (l *checkinLogic) GetCheckinQRCode(ctx context.Context, req *types.GetCheckinQRCodeReq) (*types.GetCheckinQRCodeResp, error) {
	state, err := l.GetCheckinState(ctx, &types.GetCheckinStateReq{Code: req.Code})
	if err != nil {
		return nil, err
	}
	if state.Status != "active" {
		l.svcCtx.Logger.Warn("[CheckinLogic] 当前时间不允许签发签到二维码",
			zap.String("status", state.Status),
			zap.String("checkin_start_time", state.CheckinStartTime),
			zap.String("checkin_end_time", state.CheckinEndTime),
		)
		return nil, errorx.New(errorx.Conflict, "当前时间不允许签到")
	}

	now := time.Now()
	expiresAt := now.Add(checkinQRCodeLifetime)
	nonce := make([]byte, 16)
	if _, err := rand.Read(nonce); err != nil {
		l.svcCtx.Logger.Error("[CheckinLogic] 生成签到二维码随机值失败", zap.Error(err))
		return nil, errorx.Wrap(errorx.InternalServer, "生成签到二维码失败", err)
	}

	payload := fmt.Sprintf(
		"v1.%s.%d.%d.%s",
		req.Code,
		now.Unix(),
		expiresAt.Unix(),
		base64.RawURLEncoding.EncodeToString(nonce),
	)
	signer := hmac.New(sha256.New, []byte(l.svcCtx.Config.JWT.Secret))
	if _, err := signer.Write([]byte(payload)); err != nil {
		l.svcCtx.Logger.Error("[CheckinLogic] 签名签到二维码失败", zap.Error(err))
		return nil, errorx.Wrap(errorx.InternalServer, "生成签到二维码失败", err)
	}
	signature := base64.RawURLEncoding.EncodeToString(signer.Sum(nil))
	token := payload + "." + signature

	participantURL, err := url.Parse(strings.TrimRight(l.svcCtx.Config.Participant.BaseURL, "/") + "/checkin")
	if err != nil || participantURL.Scheme == "" || participantURL.Host == "" {
		l.svcCtx.Logger.Error("[CheckinLogic] 参与者端地址配置无效",
			zap.String("base_url", l.svcCtx.Config.Participant.BaseURL),
			zap.Error(err),
		)
		return nil, errorx.New(errorx.InternalServer, "参与者端地址配置无效")
	}
	query := participantURL.Query()
	query.Set("token", token)
	participantURL.RawQuery = query.Encode()

	image, err := qrcode.Encode(participantURL.String(), qrcode.Medium, 360)
	if err != nil {
		l.svcCtx.Logger.Error("[CheckinLogic] 生成签到二维码图片失败", zap.Error(err))
		return nil, errorx.Wrap(errorx.InternalServer, "生成签到二维码失败", err)
	}

	// TODO(checkin-identity): H5 提交签到时，将 FingerprintJS 等浏览器指纹库生成的标识与 UA、屏幕参数、Canvas 特征组合后哈希，
	// 再结合所属企业、真实姓名及手机号或邮箱写入签到记录。同一设备或浏览器默认只允许代入一名参与者；命中重复或高风险特征时，
	// 升级为邮箱验证码校验。该方案配合 30 秒动态二维码，目标是拦截约八成常见的随手代签，但不能作为强身份认证或保证绝对准确率。
	return &types.GetCheckinQRCodeResp{
		Token:        token,
		QRCode:       "data:image/png;base64," + base64.StdEncoding.EncodeToString(image),
		ExpiresAt:    expiresAt.Format(time.RFC3339),
		RefreshAfter: uint8(checkinQRCodeLifetime / time.Second),
	}, nil
}

func (l *checkinLogic) CreateCheckinSession(ctx context.Context, req *types.CreateCheckinSessionReq) (*types.CreateCheckinSessionResp, error) {
	code, err := l.verifyQRCodeToken(req.Token)
	if err != nil {
		l.svcCtx.Logger.Warn("[CheckinLogic] 拒绝无效的签到二维码凭证", zap.Error(err))
		return nil, errorx.New(errorx.Unauthorized, "签到二维码已失效，请重新扫码")
	}

	state, err := l.GetCheckinState(ctx, &types.GetCheckinStateReq{Code: code})
	if err != nil {
		return nil, err
	}
	if state.Status != "active" {
		l.svcCtx.Logger.Warn("[CheckinLogic] 当前签到状态不允许创建签到会话",
			zap.String("status", state.Status),
		)
		return nil, errorx.New(errorx.Conflict, "当前时间不允许签到")
	}

	config, err := l.loadCheckinConfig(ctx)
	if err != nil {
		return nil, err
	}
	sessionID, expiresAt, err := l.createSessionToken(code)
	if err != nil {
		l.svcCtx.Logger.Error("[CheckinLogic] 创建签到会话失败", zap.Error(err))
		return nil, errorx.Wrap(errorx.InternalServer, "创建签到会话失败", err)
	}
	mode := config.Mode
	if mode == 0 {
		mode = 1
	}

	return &types.CreateCheckinSessionResp{
		SessionID: sessionID,
		ExpiresAt: expiresAt.Format(time.RFC3339),
		Activity: types.CheckinActivityResp{
			Code:          code,
			Name:          "FortuneFinger 年度盛典",
			Company:       "FortuneFinger",
			Description:   "欢迎来到活动现场，请完善信息完成签到。",
			EndTime:       state.ActivityEndTime,
			EndsInSeconds: state.ActivityEndsInSeconds,
		},
		Config: types.CheckinSessionConfigResp{
			Mode:           mode,
			RequireName:    config.RequireName || mode == 2,
			RequireCompany: config.RequireCompany,
			AllowAvatar:    config.AllowAvatar,
			AllowMessage:   true,
		},
	}, nil
}

func (l *checkinLogic) SubmitCheckin(ctx context.Context, req *types.SubmitCheckinReq, ip string) error {
	code, err := l.verifySessionToken(req.SessionID)
	if err != nil {
		l.svcCtx.Logger.Warn("[CheckinLogic] 拒绝无效的签到会话", zap.Error(err))
		return errorx.New(errorx.Unauthorized, "签到会话已失效，请重新扫码")
	}

	sessionUsedKey := constant.CheckinSessionUsedKeyPrefix + hashString(req.SessionID)
	_, used, err := l.svcCtx.Redis.Get(ctx, sessionUsedKey)
	if err != nil {
		l.svcCtx.Logger.Error("[CheckinLogic] 读取签到会话状态失败", zap.Error(err))
		return errorx.Wrap(errorx.ServiceUnavailable, "签到服务暂时不可用", err)
	}
	if used {
		l.svcCtx.Logger.Warn("[CheckinLogic] 签到会话已使用")
		return errorx.New(errorx.Conflict, "签到会话已使用，请重新扫码")
	}

	activity, err := l.activityRepo.FindByCode(ctx, code)
	if err != nil {
		return err
	}
	if activity == nil {
		return errorx.New(errorx.NotFound, "抽奖活动不存在")
	}
	now := time.Now()
	clock := time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), now.Minute(), now.Second(), 0, time.UTC)
	if clock.Before(activity.CheckinStartTime) || !clock.Before(activity.CheckinEndTime) {
		l.svcCtx.Logger.Warn("[CheckinLogic] 当前时间不允许提交签到",
			zap.Uint64("activity_id", activity.ID),
			zap.Time("checkin_start_time", activity.CheckinStartTime),
			zap.Time("checkin_end_time", activity.CheckinEndTime),
		)
		return errorx.New(errorx.Conflict, "当前时间不允许签到")
	}

	config, err := l.loadCheckinConfig(ctx)
	if err != nil {
		return err
	}

	orgID := req.OrgID
	if orgID == 0 {
		if config.RequireCompany {
			return errorx.New(errorx.InvalidParameter, "请选择所属企业")
		}
	} else {
		org, findErr := l.orgRepo.FindByID(ctx, orgID)
		if findErr != nil {
			return findErr
		}
		if org == nil {
			return errorx.New(errorx.InvalidParameter, "所属企业不存在")
		}
		if org.Status != 1 {
			return errorx.New(errorx.Conflict, "所属企业已被禁用")
		}
		if org.Types != 2 || org.ParentID == 0 {
			return errorx.New(errorx.InvalidParameter, "所属企业不合法")
		}
	}

	if req.AvatarStorageID != 0 {
		storage, findErr := l.storageRepo.FindByID(ctx, req.AvatarStorageID)
		if findErr != nil {
			return findErr
		}
		if storage == nil {
			return errorx.New(errorx.InvalidParameter, "头像文件不存在")
		}
		if storage.Scene != "avatar" {
			return errorx.New(errorx.InvalidParameter, "头像文件类型不合法")
		}
	}

	mobile := normalizeMobile(req.Mobile)
	if !isValidMobile(mobile) {
		return errorx.New(errorx.InvalidParameter, "手机号码格式不正确")
	}

	identityHash := l.checkinIdentityHash(activity.ID, mobile)
	existing, err := l.checkinRepo.FindByActivityAndIdentity(ctx, activity.ID, identityHash)
	if err != nil {
		return err
	}
	if existing != nil {
		l.svcCtx.Logger.Warn("[CheckinLogic] 参与者重复签到", zap.Uint64("activity_id", activity.ID))
		return errorx.New(errorx.Conflict, "该手机号已完成签到，无需重复签到")
	}

	if req.Fingerprint != nil && req.Fingerprint.InstanceID != "" {
		record, findErr := l.fingerprintRepo.FindLatestCheckinByActivityAndBrowserInstance(
			ctx, activity.ID, hashString(req.Fingerprint.InstanceID),
		)
		if findErr != nil {
			return findErr
		}
		if record != nil && record.CheckinID != 0 && record.IdentityHash != identityHash {
			l.saveFingerprint(
				ctx, activity.ID, 0, identityHash, req.SessionID, ip, req.Fingerprint,
				checkinDecisionReject, "同一设备已为其他身份签到",
			)
			l.svcCtx.Logger.Warn("[CheckinLogic] 同一设备尝试为其他身份签到",
				zap.Uint64("activity_id", activity.ID),
			)
			return errorx.New(errorx.Conflict, "该设备已为其他参与者签到，请联系工作人员")
		}
	}

	checkin := &model.FortuneCheckin{
		ActivityID:   activity.ID,
		OrgID:        orgID,
		RosterID:     0,
		Name:         strings.TrimSpace(req.Name),
		Mobile:       mobile,
		IdentityHash: identityHash,
		Avatar:       req.AvatarStorageID,
		CheckedInAt:  now,
	}
	id, err := l.checkinRepo.Create(ctx, checkin)
	if err != nil {
		if duplicate, findErr := l.checkinRepo.FindByActivityAndIdentity(ctx, activity.ID, identityHash); findErr == nil && duplicate != nil {
			l.svcCtx.Logger.Warn("[CheckinLogic] 参与者重复签到", zap.Uint64("activity_id", activity.ID))
			return errorx.New(errorx.Conflict, "该手机号已完成签到，无需重复签到")
		}
		l.svcCtx.Logger.Error("[CheckinLogic] 新增签到记录失败",
			zap.Uint64("activity_id", activity.ID),
			zap.Uint64("org_id", orgID),
			zap.Error(err),
		)
		return err
	}

	l.svcCtx.Logger.Info("[CheckinLogic] 参与者签到成功",
		zap.Uint64("activity_id", activity.ID),
		zap.Uint64("checkin_id", id),
		zap.Uint64("org_id", orgID),
	)

	if err := l.svcCtx.Redis.Set(ctx, sessionUsedKey, "1", checkinSessionLifetime); err != nil {
		l.svcCtx.Logger.Error("[CheckinLogic] 标记签到会话已使用失败", zap.Error(err))
	}
	l.saveFingerprint(
		ctx, activity.ID, id, identityHash, req.SessionID, ip, req.Fingerprint,
		checkinDecisionAllow, "",
	)
	return nil
}

// saveFingerprint 记录本次签到的设备指纹。指纹属于辅助数据，写入失败不改变签到结果。
func (l *checkinLogic) saveFingerprint(
	ctx context.Context,
	activityID, checkinID uint64,
	identityHash, sessionToken, ip string,
	fingerprint *types.CheckinFingerprintPayload,
	decision uint8,
	riskReason string,
) {
	if fingerprint == nil {
		l.svcCtx.Logger.Warn("[CheckinLogic] 签到缺少设备指纹", zap.Uint64("activity_id", activityID))
		return
	}

	components, err := json.Marshal(map[string]any{
		"languages":       fingerprint.Languages,
		"client_hints":    fingerprint.ClientHints,
		"webgl_vendor":    fingerprint.WebGLVendor,
		"webgl_renderer":  fingerprint.WebGLRenderer,
		"device_memory":   fingerprint.DeviceMemory,
		"touch_supported": fingerprint.TouchSupported,
	})
	if err != nil {
		components = []byte("{}")
	}
	touchSupported := uint8(2)
	if fingerprint.TouchSupported {
		touchSupported = 1
	}
	screenHash := hashString(fmt.Sprintf(
		"%d|%d|%d|%d|%s|%d",
		fingerprint.ScreenWidth,
		fingerprint.ScreenHeight,
		fingerprint.AvailWidth,
		fingerprint.AvailHeight,
		strconv.FormatFloat(fingerprint.DevicePixelRatio, 'f', -1, 64),
		fingerprint.ColorDepth,
	))
	fingerprintHash := hashString(fmt.Sprintf(
		"%s|%s|%s|%s|%s|%s|%s|%s",
		fingerprint.UserAgent,
		fingerprint.Platform,
		fingerprint.Timezone,
		screenHash,
		fingerprint.CanvasHash,
		fingerprint.WebGLVendor,
		fingerprint.WebGLRenderer,
		fingerprint.AudioHash,
	))
	confidence := 0.3
	if fingerprint.InstanceID != "" {
		confidence = 0.8
	}

	record := &model.FortuneCheckinFingerprint{
		ActivityID:          activityID,
		CheckinID:           checkinID,
		IdentityHash:        identityHash,
		SessionHash:         hashString(sessionToken),
		BrowserInstanceHash: hashString(fingerprint.InstanceID),
		FingerprintHash:     fingerprintHash,
		FingerprintVersion:  1,
		CanvasHash:          hashString(fingerprint.CanvasHash),
		WebGLHash:           hashString(fingerprint.WebGLVendor + "|" + fingerprint.WebGLRenderer),
		AudioHash:           hashString(fingerprint.AudioHash),
		ScreenHash:          screenHash,
		UserAgentHash:       hashString(fingerprint.UserAgent),
		ClientHintsHash:     hashString(fmt.Sprintf("%v", fingerprint.ClientHints)),
		LanguagesHash:       hashString(strings.Join(fingerprint.Languages, ",")),
		ScreenWidth:         fingerprint.ScreenWidth,
		ScreenHeight:        fingerprint.ScreenHeight,
		AvailWidth:          fingerprint.AvailWidth,
		AvailHeight:         fingerprint.AvailHeight,
		DevicePixelRatio:    fingerprint.DevicePixelRatio,
		ColorDepth:          fingerprint.ColorDepth,
		Timezone:            fingerprint.Timezone,
		Platform:            fingerprint.Platform,
		Browser:             fingerprint.Browser,
		HardwareConcurrency: fingerprint.HardwareConcurrency,
		DeviceMemory:        fingerprint.DeviceMemory,
		MaxTouchPoints:      fingerprint.MaxTouchPoints,
		TouchSupported:      touchSupported,
		IPHash:              hashString(ip),
		Components:          string(components),
		Confidence:          confidence,
		SimilarityScore:     0,
		RiskReason:          riskReason,
		Decision:            decision,
	}
	if _, createErr := l.fingerprintRepo.Create(ctx, record); createErr != nil {
		l.svcCtx.Logger.Error("[CheckinLogic] 新增签到指纹记录失败",
			zap.Uint64("activity_id", activityID),
			zap.Uint64("checkin_id", checkinID),
			zap.Error(createErr),
		)
	}
}

// PrecheckCheckin 只读校验当前设备是否已经完成签到，供前端恢复到已签到用户页面。
func (l *checkinLogic) PrecheckCheckin(ctx context.Context, req *types.PrecheckCheckinReq) (*types.PrecheckCheckinResp, error) {
	code, err := l.verifySessionToken(req.SessionID)
	if err != nil {
		return nil, errorx.New(errorx.Unauthorized, "签到会话已失效，请重新扫码")
	}

	activity, err := l.activityRepo.FindByCode(ctx, code)
	if err != nil {
		return nil, err
	}
	if activity == nil {
		return nil, errorx.New(errorx.NotFound, "抽奖活动不存在")
	}
	if req.Fingerprint == nil || req.Fingerprint.InstanceID == "" {
		return &types.PrecheckCheckinResp{CheckedIn: false}, nil
	}

	record, err := l.fingerprintRepo.FindLatestCheckinByActivityAndBrowserInstance(
		ctx, activity.ID, hashString(req.Fingerprint.InstanceID),
	)
	if err != nil {
		return nil, err
	}
	if record == nil || record.CheckinID == 0 {
		return &types.PrecheckCheckinResp{CheckedIn: false}, nil
	}

	checkin, err := l.checkinRepo.FindByID(ctx, record.CheckinID)
	if err != nil {
		return nil, err
	}
	return &types.PrecheckCheckinResp{CheckedIn: checkin != nil}, nil
}

func (l *checkinLogic) loadCheckinConfig(ctx context.Context) (*types.CheckinConfig, error) {
	config, err := l.configService.GetConfigByCode(ctx, checkinConfigCode)
	if err != nil {
		return nil, err
	}
	if config == nil {
		return nil, errorx.New(errorx.NotFound, "签到配置不存在")
	}

	var value types.CheckinConfig
	if err := json.Unmarshal([]byte(config.Config), &value); err != nil {
		l.svcCtx.Logger.Error("[CheckinLogic] 解析签到配置失败",
			zap.Uint64("config_id", config.ID),
			zap.String("config_code", config.Code),
			zap.Error(err),
		)
		return nil, errorx.Wrap(errorx.InternalServer, "签到配置内容无效", err)
	}
	return &value, nil
}

func (l *checkinLogic) verifyQRCodeToken(token string) (string, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 6 || parts[0] != "v1" {
		return "", fmt.Errorf("签到二维码凭证格式无效")
	}
	payload := strings.Join(parts[:5], ".")
	signature, err := base64.RawURLEncoding.DecodeString(parts[5])
	if err != nil {
		return "", fmt.Errorf("签到二维码签名格式无效: %w", err)
	}
	signer := hmac.New(sha256.New, []byte(l.svcCtx.Config.JWT.Secret))
	_, _ = signer.Write([]byte(payload))
	if !hmac.Equal(signature, signer.Sum(nil)) {
		return "", fmt.Errorf("签到二维码签名无效")
	}
	expiresUnix, err := strconv.ParseInt(parts[3], 10, 64)
	if err != nil || time.Now().Unix() > expiresUnix {
		return "", fmt.Errorf("签到二维码凭证已过期")
	}
	return parts[1], nil
}

func (l *checkinLogic) createSessionToken(code string) (string, time.Time, error) {
	expiresAt := time.Now().Add(checkinSessionLifetime)
	nonce := make([]byte, 24)
	if _, err := rand.Read(nonce); err != nil {
		return "", time.Time{}, err
	}
	payload := fmt.Sprintf(
		"s1.%s.%d.%s",
		code,
		expiresAt.Unix(),
		base64.RawURLEncoding.EncodeToString(nonce),
	)
	signer := hmac.New(sha256.New, []byte(l.svcCtx.Config.JWT.Secret))
	_, _ = signer.Write([]byte(payload))
	return payload + "." + base64.RawURLEncoding.EncodeToString(signer.Sum(nil)), expiresAt, nil
}

func (l *checkinLogic) verifySessionToken(token string) (string, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 5 || parts[0] != "s1" {
		return "", fmt.Errorf("签到会话凭证格式无效")
	}
	payload := strings.Join(parts[:4], ".")
	signature, err := base64.RawURLEncoding.DecodeString(parts[4])
	if err != nil {
		return "", fmt.Errorf("签到会话签名格式无效: %w", err)
	}
	signer := hmac.New(sha256.New, []byte(l.svcCtx.Config.JWT.Secret))
	_, _ = signer.Write([]byte(payload))
	if !hmac.Equal(signature, signer.Sum(nil)) {
		return "", fmt.Errorf("签到会话签名无效")
	}
	expiresUnix, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil || time.Now().Unix() > expiresUnix {
		return "", fmt.Errorf("签到会话凭证已过期")
	}
	return parts[1], nil
}

// checkinIdentityHash 以「活动 + 规范化手机号」作为签到唯一身份。
// 姓名仅用于展示，不参与唯一性，避免同一手机号换名字重复签到。
func (l *checkinLogic) checkinIdentityHash(activityID uint64, mobile string) string {
	value := fmt.Sprintf("%d|%s", activityID, mobile)
	signer := hmac.New(sha256.New, []byte(l.svcCtx.Config.JWT.Secret))
	_, _ = signer.Write([]byte(value))
	return hex.EncodeToString(signer.Sum(nil))
}

func normalizeMobile(value string) string {
	var b strings.Builder
	for _, r := range value {
		switch r {
		case ' ', '-', '\t', '(', ')':
			continue
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func isValidMobile(value string) bool {
	if len(value) < 6 || len(value) > 20 {
		return false
	}
	for i, r := range value {
		if r == '+' && i == 0 {
			continue
		}
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func hashString(value string) string {
	digest := sha256.Sum256([]byte(value))
	return hex.EncodeToString(digest[:])
}
