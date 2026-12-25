package tglogin

import "testing"

// signedUser carries a hash computed independently of this package, with
// HMAC-SHA256(key=SHA256(token), message=data-check-string) as documented at
// https://core.telegram.org/widgets/login#checking-authorization
func signedUser() LoginUser {
	return LoginUser{
		ID:        42,
		FirstName: "Ann",
		LastName:  "Lee",
		Username:  "annlee",
		PhotoUrl:  "https://t.me/i/ann.jpg",
		AuthDate:  1700000000,
		Hash:      "6b0a3a397117580ff4715e27fe1e279205786ab670d74e099a6680387c087de8",
	}
}

const testToken = "123456:TEST"

func TestLoginUser_IsFromTelegram(t *testing.T) {
	t.Parallel()
	for name, tt := range map[string]struct {
		mutate func(*LoginUser)
		token  string
		want   bool
	}{
		"genuine": {token: testToken, want: true},
		"genuine without optional fields": {
			mutate: func(u *LoginUser) {
				u.LastName, u.Username, u.PhotoUrl = "", "", ""
				u.Hash = "428bb7b18e184fa5db0e8d961214b71c1b5503514a96ce143befb8c1d260befb"
			},
			token: testToken, want: true,
		},
		"tampered id":        {mutate: func(u *LoginUser) { u.ID++ }, token: testToken},
		"tampered username":  {mutate: func(u *LoginUser) { u.Username = "admin" }, token: testToken},
		"dropped last name":  {mutate: func(u *LoginUser) { u.LastName = "" }, token: testToken},
		"tampered auth date": {mutate: func(u *LoginUser) { u.AuthDate++ }, token: testToken},
		"no hash":            {mutate: func(u *LoginUser) { u.Hash = "" }, token: testToken},
		"another bot":        {token: "123456:OTHER"},
		"empty token": {
			mutate: func(u *LoginUser) { u.Hash = computeLoginHash(u.checkString(), "") },
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			user := signedUser()
			if tt.mutate != nil {
				tt.mutate(&user)
			}
			if got := user.IsFromTelegram(tt.token); got != tt.want {
				t.Errorf("IsFromTelegram() = %v, want %v", got, tt.want)
			}
		})
	}
}
