package auth

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"hotgo/internal/logic/mojing/shared"
	mojingdb "hotgo/internal/logic/mojinginfra/db"
	"hotgo/internal/service"
)

type sMojingAuth struct{}

type identityInput struct {
	IdentityType string
	Issuer       string
	Subject      string
	Provider     string
	Channel      string
	SubjectType  string
	Mobile       string
	Email        string
	Username     string
	PasswordHash string
	Nickname     string
	RawProfile   g.Map
}

func init() {
	service.RegisterMojingAuth(New())
}

func New() service.IMojingAuth {
	return &sMojingAuth{}
}

func (s *sMojingAuth) SendVerificationCode(ctx context.Context, req g.Map) (g.Map, error) {
	targetType := strings.ToLower(shared.StringField(req, "target_type"))
	target := shared.NormalizeIdentity(targetType, shared.StringField(req, "target"))
	if targetType != "phone" && targetType != "email" {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "AUTH_TARGET_INVALID")
	}
	if target == "" {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "AUTH_TARGET_INVALID")
	}
	scene := shared.FirstText(shared.StringField(req, "scene"), "login")
	if scene != "login" && scene != "bind" && scene != "reset_password" {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "AUTH_SCENE_INVALID")
	}
	code := shared.FirstText(shared.StringField(req, "code"), "123456")
	ttl := shared.IntField(req, "ttl_seconds")
	if ttl == 0 {
		ttl = 300
	}
	eventID := uuid.NewString()
	expiresAt := time.Now().Add(time.Duration(ttl) * time.Second)
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.auth_verification_events
		  (id, target_type, target, scene, code_hash, status, provider, expires_at)
		values ($1,$2,$3,$4,$5,'sent','acceptance',$6)
	`, eventID, targetType, target, scene, shared.CodeHash(targetType, target, code), expiresAt)
	if err != nil {
		return nil, err
	}
	return g.Map{
		"event_id":    eventID,
		"target_type": targetType,
		"target":      target,
		"scene":       scene,
		"expires_at":  expiresAt.Format(time.RFC3339Nano),
	}, nil
}

func (s *sMojingAuth) WechatMiniProgramLogin(ctx context.Context, req g.Map, meta service.MojingRequestContext) (g.Map, error) {
	platform := shared.FirstText(shared.StringField(req, "client_platform"), "wechat_miniprogram")
	if platform != "wechat_miniprogram" && platform != "wechat_miniapp" {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "AUTH_PLATFORM_INVALID")
	}
	phoneCode := shared.StringField(req, "phone_code")
	if phoneCode == "" {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "AUTH_WECHAT_PHONE_REQUIRED")
	}
	mobile, err := lookupWechatPhoneNumber(ctx, phoneCode)
	if err != nil {
		return nil, err
	}
	mobile = shared.NormalizeIdentity("phone", mobile)
	if mobile == "" {
		return nil, shared.Fail(gcode.CodeBusinessValidationFailed, "AUTH_WECHAT_PHONE_LOOKUP_FAILED")
	}
	userID, identityID, err := s.enterAccountByPhone(ctx, identityInput{
		IdentityType: "phone",
		Subject:      mobile,
		Provider:     "phone",
		Channel:      shared.ChannelFromPlatform(platform),
		SubjectType:  shared.MapIdentitySubjectType("phone"),
		Mobile:       mobile,
		Nickname:     shared.StringField(req, "nickname"),
		RawProfile: g.Map{
			"login_method": "wechat_miniprogram",
		},
	})
	if err != nil {
		return nil, err
	}
	return s.issueToken(ctx, userID, identityID, platform, shared.StringField(req, "client_id"), "wechat_miniprogram", meta)
}

func (s *sMojingAuth) PhoneCodeLogin(ctx context.Context, req g.Map, meta service.MojingRequestContext) (g.Map, error) {
	return s.otpLogin(ctx, req, "phone", meta)
}

func (s *sMojingAuth) EmailCodeLogin(ctx context.Context, req g.Map, meta service.MojingRequestContext) (g.Map, error) {
	return s.otpLogin(ctx, req, "email", meta)
}

func (s *sMojingAuth) otpLogin(ctx context.Context, req g.Map, targetType string, meta service.MojingRequestContext) (g.Map, error) {
	target := shared.StringField(req, "phone")
	if targetType == "email" {
		target = shared.StringField(req, "email")
	}
	target = shared.NormalizeIdentity(targetType, target)
	if target == "" || shared.StringField(req, "code") == "" {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "AUTH_OTP_REQUIRED")
	}
	if err := s.verifyCode(ctx, targetType, target, shared.StringField(req, "code"), "login"); err != nil {
		return nil, err
	}
	in := identityInput{
		IdentityType: targetType,
		Subject:      target,
		Provider:     targetType,
		Channel:      shared.ChannelFromPlatform(shared.StringField(req, "client_platform")),
		SubjectType:  shared.MapIdentitySubjectType(targetType),
		Nickname:     shared.StringField(req, "nickname"),
		RawProfile:   g.Map{"login_method": targetType + "_otp"},
	}
	if targetType == "phone" {
		in.Mobile = target
	} else {
		in.Email = target
	}
	var (
		userID     string
		identityID string
		err        error
	)
	if targetType == "phone" {
		userID, identityID, err = s.enterAccountByPhone(ctx, in)
	} else {
		userID, identityID, err = s.upsertIdentityUser(ctx, in)
	}
	if err != nil {
		return nil, err
	}
	return s.issueToken(ctx, userID, identityID, shared.NormalizePlatform(shared.StringField(req, "client_platform")), shared.StringField(req, "client_id"), targetType+"_otp", meta)
}

func (s *sMojingAuth) PasswordRegister(ctx context.Context, req g.Map, meta service.MojingRequestContext) (g.Map, error) {
	username := shared.NormalizeIdentity("username", shared.StringField(req, "username"))
	password := shared.StringField(req, "password")
	if username == "" || len(password) < 8 {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "AUTH_PASSWORD_INVALID")
	}
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	userID, identityID, err := s.upsertIdentityUser(ctx, identityInput{
		IdentityType: "username",
		Subject:      username,
		Provider:     "password",
		Channel:      shared.ChannelFromPlatform(shared.StringField(req, "client_platform")),
		SubjectType:  "username",
		Username:     username,
		PasswordHash: string(passwordHash),
		Nickname:     shared.StringField(req, "nickname"),
		RawProfile:   g.Map{"login_method": "password_register"},
	})
	if err != nil {
		return nil, err
	}
	return s.issueToken(ctx, userID, identityID, shared.NormalizePlatform(shared.StringField(req, "client_platform")), shared.StringField(req, "client_id"), "password_register", meta)
}

func (s *sMojingAuth) PasswordLogin(ctx context.Context, req g.Map, meta service.MojingRequestContext) (g.Map, error) {
	username := shared.NormalizeIdentity("username", shared.StringField(req, "username"))
	record, err := mojingdb.DB().GetOne(ctx, `
		select u.id::text as user_id, ai.id::text as identity_id, coalesce(u.password_hash, '') as password_hash
		from backend.users u
		join backend.auth_identities ai on ai.user_id = u.id and ai.deleted = false
		where u.deleted = false
		  and lower(u.username) = $1
		  and ai.identity_type = 'username'
		  and ai.subject = $1
		limit 1
	`, username)
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() || bcrypt.CompareHashAndPassword([]byte(record["password_hash"].String()), []byte(shared.StringField(req, "password"))) != nil {
		return nil, shared.Fail(gcode.CodeNotAuthorized, "AUTH_PASSWORD_INVALID")
	}
	return s.issueToken(ctx, record["user_id"].String(), record["identity_id"].String(), shared.NormalizePlatform(shared.StringField(req, "client_platform")), shared.StringField(req, "client_id"), "password", meta)
}

func (s *sMojingAuth) Refresh(ctx context.Context, req g.Map, meta service.MojingRequestContext) (g.Map, error) {
	record, err := mojingdb.DB().GetOne(ctx, `
		select id::text as token_id, user_id::text as user_id, identity_id::text as identity_id, client_platform
		from backend.auth_tokens
		where refresh_token_hash = $1 and deleted = false and revoked_at is null and refresh_expires_at > now()
	`, shared.HashSecret(shared.StringField(req, "refresh_token")))
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, shared.Fail(gcode.CodeNotAuthorized, "AUTH_REFRESH_INVALID")
	}
	if _, err := mojingdb.DB().Exec(ctx, `update backend.auth_tokens set revoked_at = now(), revoke_reason = 'refreshed', updated_at = now() where id = $1`, record["token_id"].String()); err != nil {
		return nil, err
	}
	return s.issueToken(ctx, record["user_id"].String(), record["identity_id"].String(), record["client_platform"].String(), shared.StringField(req, "client_id"), "refresh", meta)
}

func (s *sMojingAuth) Logout(ctx context.Context, meta service.MojingRequestContext) (g.Map, error) {
	auth, err := AuthenticateBearer(ctx, meta.Authorization)
	if err != nil {
		return nil, err
	}
	_, err = mojingdb.DB().Exec(ctx, `update backend.auth_tokens set revoked_at = now(), revoke_reason = 'logout', updated_at = now() where id = $1`, auth.TokenID)
	if err != nil {
		return nil, err
	}
	return g.Map{"logged_out": true}, nil
}

func (s *sMojingAuth) Me(ctx context.Context, meta service.MojingRequestContext) (g.Map, error) {
	auth, err := AuthenticateBearer(ctx, meta.Authorization)
	if err != nil {
		return nil, err
	}
	return s.userProfile(ctx, auth.UserID)
}

func (s *sMojingAuth) UpdateProfile(ctx context.Context, req g.Map, meta service.MojingRequestContext) (g.Map, error) {
	auth, err := AuthenticateBearer(ctx, meta.Authorization)
	if err != nil {
		return nil, err
	}
	if _, err := mojingdb.DB().Exec(ctx, `
		update backend.users
		set nickname = coalesce($2, nickname),
		    avatar_url = coalesce($3, avatar_url),
		    locale = coalesce($4, locale),
		    timezone = coalesce($5, timezone),
		    updated_at = now()
		where id = $1 and deleted = false
	`, auth.UserID, shared.PtrStringField(req, "nickname"), shared.PtrStringField(req, "avatar_url"), shared.PtrStringField(req, "locale"), shared.PtrStringField(req, "timezone")); err != nil {
		return nil, err
	}
	return s.userProfile(ctx, auth.UserID)
}

func uploadUserAvatarThroughMedia(ctx context.Context, file *ghttp.UploadFile, meta service.MojingRequestContext) (string, error) {
	uploaded, err := service.MojingMedia().UploadMediaAsset(ctx, file, g.Map{"source_type": "user_avatar"}, meta)
	if err != nil {
		return "", err
	}
	return avatarURLFromUpload(uploaded)
}

func avatarURLFromUpload(uploaded g.Map) (string, error) {
	avatarURL := strings.TrimSpace(g.NewVar(uploaded["stable_url"]).String())
	if !strings.HasPrefix(avatarURL, "http://") && !strings.HasPrefix(avatarURL, "https://") {
		return "", shared.Fail(gcode.CodeInvalidParameter, "AVATAR_URL_INVALID")
	}
	return avatarURL, nil
}

func (s *sMojingAuth) UploadAvatar(ctx context.Context, file *ghttp.UploadFile, meta service.MojingRequestContext) (g.Map, error) {
	if _, err := AuthenticateBearer(ctx, meta.Authorization); err != nil {
		return nil, err
	}
	if file == nil || file.FileHeader == nil {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "AVATAR_FILE_REQUIRED")
	}
	avatarURL, err := uploadUserAvatarThroughMedia(ctx, file, meta)
	if err != nil {
		return nil, err
	}
	return s.UpdateProfile(ctx, g.Map{"avatar_url": avatarURL}, meta)
}

func (s *sMojingAuth) verifyCode(ctx context.Context, targetType, target, code, scene string) error {
	record, err := mojingdb.DB().GetOne(ctx, `
		select id::text as id, status, coalesce(code_hash,'') as code_hash, expires_at
		from backend.auth_verification_events
		where target_type = $1 and target = $2 and scene = $3 and deleted = false
		order by sent_at desc
		limit 1
	`, targetType, target, scene)
	if err != nil {
		return err
	}
	return applyVerificationResult(ctx, record, targetType, target, code)
}

func (s *sMojingAuth) RebindMobile(ctx context.Context, req g.Map, meta service.MojingRequestContext) (g.Map, error) {
	auth, err := AuthenticateBearer(ctx, meta.Authorization)
	if err != nil {
		return nil, err
	}
	phone := shared.NormalizeIdentity("phone", shared.StringField(req, "phone"))
	code := shared.StringField(req, "code")
	if phone == "" || code == "" {
		return nil, shared.Fail(gcode.CodeInvalidParameter, "AUTH_OTP_REQUIRED")
	}
	if err := s.verifyCode(ctx, "phone", phone, code, "bind"); err != nil {
		return nil, err
	}
	err = mojingdb.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Exec(`select pg_advisory_xact_lock(hashtextextended($1, 0))`, phoneAccountLockKey(phone)); err != nil {
			return err
		}
		occupied, err := phoneOwnedByOther(tx, auth.UserID, phone)
		if err != nil {
			return err
		}
		if occupied {
			return shared.Fail(gcode.CodeBusinessValidationFailed, "AUTH_MOBILE_OCCUPIED")
		}
		return applyMobileRebind(tx, auth.UserID, phone)
	})
	if err != nil {
		return nil, err
	}
	return s.userProfile(ctx, auth.UserID)
}

func (s *sMojingAuth) enterAccountByPhone(ctx context.Context, in identityInput) (string, string, error) {
	if in.Channel == "" {
		in.Channel = "app"
	}
	if in.RawProfile == nil {
		in.RawProfile = g.Map{}
	}
	rawProfile, err := json.Marshal(in.RawProfile)
	if err != nil {
		return "", "", err
	}
	var userID, identityID string
	err = mojingdb.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, err := tx.Exec(`select pg_advisory_xact_lock(hashtextextended($1, 0))`, phoneAccountLockKey(in.Mobile)); err != nil {
			return err
		}
		record, err := tx.GetOne(`
			select user_id::text as user_id, id::text as identity_id
			from backend.auth_identities
			where identity_type = 'phone' and subject = $1 and deleted = false
			limit 1
		`, in.Mobile)
		if err != nil {
			return err
		}
		if !record.IsEmpty() {
			userID = record["user_id"].String()
			identityID = record["identity_id"].String()
			return touchPhoneAccount(tx, userID, identityID, in, rawProfile)
		}
		userID = uuid.NewString()
		identityID = uuid.NewString()
		return insertPhoneAccount(tx, userID, identityID, in, rawProfile)
	})
	if err != nil {
		return "", "", err
	}
	return userID, identityID, nil
}

func applyVerificationResult(ctx context.Context, record gdb.Record, targetType, target, code string) error {
	switch verificationAction(record, targetType, target, code) {
	case "missing":
		return shared.Fail(gcode.CodeInvalidParameter, "AUTH_OTP_REQUIRED")
	case "replay":
		return shared.Fail(gcode.CodeInvalidParameter, "AUTH_OTP_REPLAYED")
	case "expire":
		_, _ = mojingdb.DB().Exec(ctx, `update backend.auth_verification_events set status = 'expired', updated_at = now() where id = $1`, record["id"].String())
		return shared.Fail(gcode.CodeInvalidParameter, "AUTH_OTP_EXPIRED")
	case "fail":
		_, _ = mojingdb.DB().Exec(ctx, `update backend.auth_verification_events set failed_count = failed_count + 1, last_failed_at = now(), updated_at = now() where id = $1`, record["id"].String())
		return shared.Fail(gcode.CodeInvalidParameter, "AUTH_OTP_INVALID")
	default:
		_, err := mojingdb.DB().Exec(ctx, `update backend.auth_verification_events set status = 'verified', verified_at = now(), updated_at = now() where id = $1`, record["id"].String())
		return err
	}
}

func verificationAction(record gdb.Record, targetType, target, code string) string {
	if record.IsEmpty() {
		return "missing"
	}
	status := record["status"].String()
	if status == "verified" {
		return "replay"
	}
	if time.Now().After(record["expires_at"].Time()) || status == "expired" {
		return "expire"
	}
	if record["code_hash"].String() != shared.CodeHash(targetType, target, code) {
		return "fail"
	}
	return "verify"
}

func phoneOwnedByOther(tx gdb.TX, userID, phone string) (bool, error) {
	occupied, err := tx.GetValue(`
		select exists(
			select 1 from backend.users
			where deleted = false and mobile = $2 and id::text <> $1
		) or exists(
			select 1 from backend.auth_identities
			where deleted = false and identity_type = 'phone' and subject = $2 and user_id::text <> $1
		)
	`, userID, phone)
	if err != nil {
		return false, err
	}
	return occupied.Bool(), nil
}

func applyMobileRebind(tx gdb.TX, userID, phone string) error {
	user, err := tx.GetOne(`
		select id::text as id
		from backend.users
		where id = $1 and deleted = false
		for update
	`, userID)
	if err != nil {
		return err
	}
	if user.IsEmpty() {
		return shared.Fail(gcode.CodeNotFound, "USER_NOT_FOUND")
	}
	if _, err := tx.Exec(`
		update backend.users
		set mobile = $2, has_phone_identity = true, updated_at = now()
		where id = $1 and deleted = false
	`, userID, phone); err != nil {
		return err
	}
	result, err := tx.Exec(`
		update backend.auth_identities
		set subject = $2, provider_subject = $2, updated_at = now()
		where user_id = $1 and identity_type = 'phone' and deleted = false
	`, userID, phone)
	if err != nil {
		return err
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if updated > 0 {
		return nil
	}
	if _, err := tx.Exec(`
		update backend.users
		set auth_identity_count = auth_identity_count + 1, updated_at = now()
		where id = $1
	`, userID); err != nil {
		return err
	}
	return insertPhoneIdentity(tx, uuid.NewString(), userID, identityInput{
		Provider:     "phone",
		Channel:      "app",
		SubjectType:  "mobile",
		IdentityType: "phone",
		Subject:      phone,
		Mobile:       phone,
	}, []byte(`{}`))
}

func (s *sMojingAuth) upsertIdentityUser(ctx context.Context, in identityInput) (string, string, error) {
	if in.Channel == "" {
		in.Channel = "app"
	}
	if in.RawProfile == nil {
		in.RawProfile = g.Map{}
	}
	rawProfile, err := json.Marshal(in.RawProfile)
	if err != nil {
		return "", "", err
	}
	record, err := mojingdb.DB().GetOne(ctx, `
		select user_id::text as user_id, id::text as identity_id
		from backend.auth_identities
		where identity_type = $1 and issuer = $2 and subject = $3 and deleted = false
		limit 1
	`, in.IdentityType, in.Issuer, in.Subject)
	if err != nil {
		return "", "", err
	}
	if record.IsEmpty() {
		userID := uuid.NewString()
		if _, err := mojingdb.DB().Exec(ctx, `
			insert into backend.users
			  (id, mobile, email, username, password_hash, password_updated_at, nickname,
			   has_phone_identity, has_email_identity, has_username_identity,
			   has_wechat_miniapp_identity, has_wechat_app_identity, auth_identity_count, last_login_at, status)
			values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,1,now(),'active')
		`, userID, shared.NullText(in.Mobile), shared.NullText(in.Email), shared.NullText(in.Username), shared.NullText(in.PasswordHash), shared.PasswordUpdatedAt(in.PasswordHash), shared.NullText(in.Nickname),
			in.IdentityType == "phone", in.IdentityType == "email", in.IdentityType == "username",
			in.IdentityType == "wechat_miniapp", in.IdentityType == "wechat_app"); err != nil {
			return "", "", err
		}
		identityID := uuid.NewString()
		if _, err := mojingdb.DB().Exec(ctx, `
			insert into backend.auth_identities
			  (id, user_id, provider, provider_channel, provider_app_id, provider_subject, subject_type,
			   identity_type, issuer, subject, verified_at, last_login_at, raw_profile)
			values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,now(),now(),$11::jsonb)
		`, identityID, userID, in.Provider, in.Channel, in.Issuer, in.Subject, in.SubjectType, in.IdentityType, in.Issuer, in.Subject, string(rawProfile)); err != nil {
			return "", "", err
		}
		return userID, identityID, nil
	}
	userID := record["user_id"].String()
	identityID := record["identity_id"].String()
	if _, err := mojingdb.DB().Exec(ctx, `
		update backend.auth_identities
		set last_login_at = now(), raw_profile = $2::jsonb, updated_at = now()
		where id = $1
	`, identityID, string(rawProfile)); err != nil {
		return "", "", err
	}
	if _, err := mojingdb.DB().Exec(ctx, `
		update backend.users
		set mobile = coalesce($2, mobile),
		    email = coalesce($3, email),
		    username = coalesce($4, username),
		    password_hash = coalesce($5, password_hash),
		    password_updated_at = coalesce($6, password_updated_at),
		    nickname = coalesce($7, nickname),
		    has_phone_identity = has_phone_identity or $8,
		    has_email_identity = has_email_identity or $9,
		    has_username_identity = has_username_identity or $10,
		    has_wechat_miniapp_identity = has_wechat_miniapp_identity or $11,
		    has_wechat_app_identity = has_wechat_app_identity or $12,
		    last_login_at = now(),
		    updated_at = now()
		where id = $1
	`, userID, shared.NullText(in.Mobile), shared.NullText(in.Email), shared.NullText(in.Username), shared.NullText(in.PasswordHash), shared.PasswordUpdatedAt(in.PasswordHash),
		shared.NullText(in.Nickname), in.IdentityType == "phone", in.IdentityType == "email", in.IdentityType == "username", in.IdentityType == "wechat_miniapp", in.IdentityType == "wechat_app"); err != nil {
		return "", "", err
	}
	return userID, identityID, nil
}

func (s *sMojingAuth) issueToken(ctx context.Context, userID, identityID, platform, clientID, loginMethod string, meta service.MojingRequestContext) (g.Map, error) {
	accessToken := "acc_" + shared.RandomToken()
	refreshToken := "ref_" + shared.RandomToken()
	if clientID == "" {
		clientID = platform + ":" + shared.HashShort(accessToken)
	}
	tokenID := uuid.NewString()
	accessExpires := time.Now().Add(2 * time.Hour)
	refreshExpires := time.Now().Add(30 * 24 * time.Hour)
	_, err := mojingdb.DB().Exec(ctx, `
		insert into backend.auth_tokens
		  (id, user_id, identity_id, client_id, client_platform, access_token_hash, refresh_token_hash,
		   access_expires_at, refresh_expires_at, last_ip, last_user_agent)
		values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10::inet,$11)
	`, tokenID, userID, identityID, clientID, platform, shared.HashSecret(accessToken), shared.HashSecret(refreshToken), accessExpires, refreshExpires, shared.FirstText(meta.RemoteIP, "127.0.0.1"), meta.UserAgent)
	if err != nil {
		return nil, err
	}
	profile, err := s.userProfile(ctx, userID)
	if err != nil {
		return nil, err
	}
	return g.Map{
		"access_token":       accessToken,
		"refresh_token":      refreshToken,
		"access_expires_at":  accessExpires.Format(time.RFC3339Nano),
		"refresh_expires_at": refreshExpires.Format(time.RFC3339Nano),
		"token_type":         "Bearer",
		"client_platform":    platform,
		"login_method":       loginMethod,
		"user":               profile,
	}, nil
}

func (s *sMojingAuth) userProfile(ctx context.Context, userID string) (g.Map, error) {
	record, err := mojingdb.DB().GetOne(ctx, `
		select mobile, email, username, nickname, avatar_url, locale, timezone,
		       has_wechat_miniapp_identity, has_wechat_app_identity, has_phone_identity, has_email_identity,
		       has_username_identity, has_bound_device, bound_device_count
		from backend.users
		where id = $1 and deleted = false
	`, userID)
	if err != nil {
		return nil, err
	}
	if record.IsEmpty() {
		return nil, shared.Fail(gcode.CodeNotFound, "USER_NOT_FOUND")
	}
	return g.Map{
		"user_id": userID,
		"profile": g.Map{
			"nickname":   record["nickname"].String(),
			"avatar_url": record["avatar_url"].String(),
			"locale":     record["locale"].String(),
			"timezone":   record["timezone"].String(),
		},
		"identity_summary": g.Map{
			"has_wechat_miniprogram": record["has_wechat_miniapp_identity"].Bool(),
			"has_wechat_app":         record["has_wechat_app_identity"].Bool(),
			"has_phone":              record["has_phone_identity"].Bool(),
			"has_email":              record["has_email_identity"].Bool(),
			"has_username":           record["has_username_identity"].Bool(),
			"mobile_masked":          shared.MaskMobile(record["mobile"].String()),
			"email_masked":           shared.MaskEmail(record["email"].String()),
			"username":               record["username"].String(),
		},
		"device_summary": g.Map{
			"has_bound_device":   record["has_bound_device"].Bool(),
			"bound_device_count": record["bound_device_count"].Int(),
		},
	}, nil
}

func insertPhoneAccount(tx gdb.TX, userID, identityID string, in identityInput, rawProfile []byte) error {
	if _, err := tx.Exec(`
		insert into backend.users
		  (id, mobile, email, username, password_hash, password_updated_at, nickname,
		   has_phone_identity, has_email_identity, has_username_identity,
		   has_wechat_miniapp_identity, has_wechat_app_identity, auth_identity_count, last_login_at, status)
		values ($1,$2,null,null,null,null,$3,true,false,false,false,false,1,now(),'active')
	`, userID, in.Mobile, shared.NullText(in.Nickname)); err != nil {
		return err
	}
	return insertPhoneIdentity(tx, identityID, userID, in, rawProfile)
}

func insertPhoneIdentity(tx gdb.TX, identityID, userID string, in identityInput, rawProfile []byte) error {
	if in.Channel == "" {
		in.Channel = "app"
	}
	if len(rawProfile) == 0 {
		rawProfile = []byte(`{}`)
	}
	subjectType := in.SubjectType
	if subjectType == "" {
		subjectType = "mobile"
	}
	_, err := tx.Exec(`
		insert into backend.auth_identities
		  (id, user_id, provider, provider_channel, provider_app_id, provider_subject, subject_type,
		   identity_type, issuer, subject, verified_at, last_login_at, raw_profile)
		values ($1,$2,'phone',$3,$4,$5,$6,'phone',$7,$5,now(),now(),$8::jsonb)
	`, identityID, userID, in.Channel, in.Issuer, in.Mobile, subjectType, in.Issuer, string(rawProfile))
	return err
}

func touchPhoneAccount(tx gdb.TX, userID, identityID string, in identityInput, rawProfile []byte) error {
	if _, err := tx.Exec(`
		update backend.auth_identities
		set last_login_at = now(), raw_profile = $2::jsonb, updated_at = now()
		where id = $1
	`, identityID, string(rawProfile)); err != nil {
		return err
	}
	_, err := tx.Exec(`
		update backend.users
		set nickname = coalesce($2, nickname),
		    has_phone_identity = true,
		    last_login_at = now(),
		    updated_at = now()
		where id = $1 and deleted = false
	`, userID, shared.NullText(in.Nickname))
	return err
}

func phoneAccountLockKey(mobile string) string {
	return "mojing-phone:" + mobile
}
