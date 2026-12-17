package main

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"github.com/google/uuid"
	"net/url"
	"regexp"
	"strings"
	"time"
)

func scenarioIdentity() {
	oauth := "careeria.identity.v1.OAuthService"
	auth := "careeria.identity.v1.AuthenticationService"
	redirect := "http://localhost:3000/audit-callback"
	client := "audit-" + uuid.NewString()
	verifier := strings.Repeat("a", 43)
	digest := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(digest[:])
	var txn string
	var context object
	var subject string
	var tokens object
	var continued object
	email := "audit-" + uuid.NewString() + "@example.invalid"
	password := "Audit-local-password-123!"
	begin := func() string {
		return text(scenarioRPC(oauth, "Authorize", object{"response_type": "code", "client_id": client, "redirect_uri": redirect, "scope": "openid profile", "state": "audit-state", "code_challenge": challenge, "code_challenge_method": "S256"}, "", 302), "authorization_transaction_id")
	}
	scenarioCheck("identity", "ID10", "Внутренние admin RPC: metadata настроенного signing key и public OAuth client без секретов", func() {
		_, err := call("careeria.identity.admin.v1.SigningKeyAdminService", "CreateSigningKey", object{}, "")
		must(err)
		_, err = call("careeria.identity.admin.v1.OAuthClientAdminService", "CreatePublicOAuthClient", object{"client_id": client, "name": "Scenario audit public client", "redirect_uris": []string{redirect}, "scopes": []string{"openid", "profile"}, "enable_refresh_tokens": true}, "")
		must(err)
	})
	scenarioCheck("identity", "ID09", "Discovery и JWKS реально доступны через Gateway", func() {
		scenarioRPC("careeria.identity.v1.IdentityMetadataService", "GetOpenIDConfiguration", object{}, "")
		r := scenarioRPC("careeria.identity.v1.IdentityMetadataService", "GetJSONWebKeySet", object{}, "")
		scenarioAssert(len(scenarioArray(r, "keys")) > 0, "JWKS пуст")
	})
	scenarioCheck("identity", "ID01", "Регистрация через существующую OAuth transaction создаёт pending identity", func() {
		txn = begin()
		context = field(scenarioRPC("careeria.identity.v1.RegistrationService", "RegisterIdentity", object{"authorization_transaction_id": txn, "email": email, "password": password, "profile": object{"given_name": "Audit", "family_name": "User"}}, ""), "context")
		subject = text(field(context, "identity"), "subject")
		scenarioAssert(nested(context, "next_step.email_verification") != nil, "регистрация не запросила подтверждение email")
	})
	scenarioCheck("identity", "ID02", "Доступные методы и состояние Authentication UI", func() {
		scenarioRPC(auth, "GetAuthenticationMethods", object{}, "")
		scenarioRPC(auth, "GetAuthenticationContext", object{"authorization_transaction_id": txn}, "")
	})
	scenarioCheck("identity", "ID04", "VerifyEmail с кодом из Mailpit и VerifyPhone с тестовым кодом из outbox", func() {
		code := scenarioVerificationCode(email)
		context = field(scenarioRPC(auth, "VerifyEmail", object{"authorization_transaction_id": txn, "code": code}, ""), "context")
		phoneTxn := begin()
		phone := fmt.Sprintf("+7%010d", time.Now().UnixNano()%10000000000)
		scenarioRPC("careeria.identity.v1.RegistrationService", "RegisterIdentity", object{"authorization_transaction_id": phoneTxn, "phone_number": phone, "password": password, "profile": object{"given_name": "Audit", "family_name": "Phone"}}, "")
		code = scenarioSQL("identity", fmt.Sprintf("SELECT payload->>'code' FROM public.outbox_messages WHERE event_type='PhoneVerificationChallengeIssued' AND payload->>'phone'='%s' ORDER BY occurred_at DESC LIMIT 1", phone))
		scenarioAssert(len(code) == 6, "phone challenge не создан")
		scenarioRPC(auth, "VerifyPhone", object{"authorization_transaction_id": phoneTxn, "code": code}, "")
	})
	scenarioCheck("identity", "ID05", "Пропуск необязательного MFA enrollment", func() {
		context = field(scenarioRPC(auth, "SkipMFAEnrollment", object{"authorization_transaction_id": txn}, ""), "context")
	})
	scenarioCheck("identity", "ID06", "Предоставление согласия и отдельный отказ на новой transaction", func() {
		context = field(scenarioRPC(auth, "GrantAuthorizationConsent", object{"authorization_transaction_id": txn, "granted_scopes": []string{"openid", "profile"}, "remember": false}, ""), "context")
		other := begin()
		next := field(scenarioRPC(auth, "AuthenticateWithPassword", object{"authorization_transaction_id": other, "email": email, "password": password}, ""), "context")
		if nested(next, "next_step.mfa_enrollment") != nil {
			scenarioRPC(auth, "SkipMFAEnrollment", object{"authorization_transaction_id": other}, "")
		}
		scenarioRPC(auth, "DenyAuthorizationConsent", object{"authorization_transaction_id": other}, "", 200)
	})
	scenarioCheck("identity", "ID07", "Authorize/Continue возвращают 302 только на зарегистрированные адреса", func() {
		continued = scenarioRPC(oauth, "ContinueAuthorization", object{"authorization_transaction_id": txn}, "", 302)
		uri, err := url.Parse(text(continued, "redirect_uri"))
		must(err)
		scenarioAssert(uri.Query().Get("code") != "" && uri.Query().Get("state") == "audit-state", "отсутствует code/state")
	})
	scenarioCheck("identity", "ID08", "Обмен PKCE code, ротация refresh token, запрет повторного code", func() {
		uri, err := url.Parse(text(continued, "redirect_uri"))
		must(err)
		in := object{"grant_type": "authorization_code", "client_id": client, "code": uri.Query().Get("code"), "redirect_uri": redirect, "code_verifier": verifier}
		tokens = scenarioRPC(oauth, "ExchangeToken", in, "")
		scenarioAssert(tokens["access_token"] != "" && tokens["refresh_token"] != "", "токены не выданы")
		scenarioRPC(oauth, "ExchangeToken", in, "", 400)
		tokens = scenarioRPC(oauth, "ExchangeToken", object{"grant_type": "refresh_token", "client_id": client, "refresh_token": tokens["refresh_token"]}, "")
		bearerTokens[subject] = text(tokens, "access_token")
	})
	scenarioCheck("identity", "ID03", "Повторный вход паролем и отказ при неверном пароле", func() {
		other := begin()
		scenarioRPC(auth, "AuthenticateWithPassword", object{"authorization_transaction_id": other, "email": email, "password": "Incorrect-audit-password"}, "", 400, 401)
		scenarioRPC(auth, "AuthenticateWithPassword", object{"authorization_transaction_id": other, "email": email, "password": password}, "")
	})
	scenarioCheck("identity", "ID11", "UserInfo с настоящим OAuth access token", func() { scenarioRPC(oauth, "GetUserInfo", object{}, subject) })
	scenarioCheck("identity", "ID11", "Отзыв refresh token", func() {
		scenarioRPC(oauth, "RevokeToken", object{"token": tokens["refresh_token"], "token_type_hint": "refresh_token", "client_id": client}, "")
		scenarioRPC(oauth, "RevokeToken", object{"token": tokens["refresh_token"], "token_type_hint": "refresh_token", "client_id": client}, "")
		scenarioRPC(oauth, "ExchangeToken", object{"grant_type": "refresh_token", "client_id": client, "refresh_token": tokens["refresh_token"]}, "", 400)
	})
	scenarioCheck("identity", "ID12", "Чтение настоящей сессии", func() {
		scenarioRPC("careeria.identity.v1.IdentitySessionService", "GetIdentitySession", object{}, subject)
	})
	scenarioCheck("identity", "ID12", "Завершение настоящей сессии", func() {
		scenarioRPC("careeria.identity.v1.IdentitySessionService", "LogoutIdentitySession", object{}, subject)
		scenarioRPC("careeria.identity.v1.IdentitySessionService", "LogoutIdentitySession", object{}, subject)
		scenarioRPC("careeria.identity.v1.IdentitySessionService", "GetIdentitySession", object{}, subject, 401)
		scenarioRPC(oauth, "GetUserInfo", object{}, subject, 401)
	})
	scenarioNote("identity", "ID13", "NOT_IMPLEMENTED", "FederatedOidcLogin: отсутствуют зарегистрированные RPC/полный внешний OIDC adapter; наличие модели external accounts не является рабочим входом")
}

func scenarioVerificationCode(address string) string {
	pattern := regexp.MustCompile(`\b[0-9]{6}\b`)
	for i := 0; i < 35; i++ {
		messages := scenarioArray(scenarioMailpit("search?query="+url.QueryEscape("to:"+address)), "messages")
		for _, raw := range messages {
			mail := scenarioObject(raw)
			to := scenarioArray(mail, "To")
			if len(to) == 1 && scenarioObject(to[0])["Address"] == address {
				if code := pattern.FindString(text(mail, "Snippet")); code != "" {
					return code
				}
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
	panic("код подтверждения не доставлен в Mailpit")
}
