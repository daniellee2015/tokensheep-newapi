package common

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInitSMTPSettingsFromEnvLoadsSMTPConfiguration(t *testing.T) {
	previousServer := SMTPServer
	previousPort := SMTPPort
	previousSSLEnabled := SMTPSSLEnabled
	previousStartTLSEnabled := SMTPStartTLSEnabled
	previousInsecureSkipVerify := SMTPInsecureSkipVerify
	previousAccount := SMTPAccount
	previousFrom := SMTPFrom
	previousToken := SMTPToken
	previousForceAuthLogin := SMTPForceAuthLogin
	t.Cleanup(func() {
		SMTPServer = previousServer
		SMTPPort = previousPort
		SMTPSSLEnabled = previousSSLEnabled
		SMTPStartTLSEnabled = previousStartTLSEnabled
		SMTPInsecureSkipVerify = previousInsecureSkipVerify
		SMTPAccount = previousAccount
		SMTPFrom = previousFrom
		SMTPToken = previousToken
		SMTPForceAuthLogin = previousForceAuthLogin
	})
	for _, key := range []string{
		"SMTP_SERVER",
		"SMTP_PORT",
		"SMTP_SSL_ENABLED",
		"SMTP_STARTTLS_ENABLE",
		"SMTP_STARTTLS_ENABLED",
		"SMTP_INSECURE_SKIP_VERIFY",
		"SMTP_TLS_INSECURE_SKIP_VERIFY",
		"SMTP_ACCOUNT",
		"SMTP_FROM",
		"SMTP_TOKEN",
		"SMTP_FORCE_AUTH_LOGIN",
	} {
		t.Setenv(key, "")
	}
	t.Setenv("SMTP_SERVER", "smtp.example.com")
	t.Setenv("SMTP_PORT", "465")
	t.Setenv("SMTP_SSL_ENABLED", "true")
	t.Setenv("SMTP_STARTTLS_ENABLE", "true")
	t.Setenv("SMTP_INSECURE_SKIP_VERIFY", "true")
	t.Setenv("SMTP_ACCOUNT", "account@example.com")
	t.Setenv("SMTP_FROM", "sender@example.com")
	t.Setenv("SMTP_TOKEN", "secret")
	t.Setenv("SMTP_FORCE_AUTH_LOGIN", "true")

	SMTPServer = ""
	SMTPPort = 587
	SMTPSSLEnabled = false
	SMTPStartTLSEnabled = false
	SMTPInsecureSkipVerify = false
	SMTPAccount = ""
	SMTPFrom = ""
	SMTPToken = ""
	SMTPForceAuthLogin = false

	initSMTPSettingsFromEnv()

	assert.Equal(t, "smtp.example.com", SMTPServer)
	assert.Equal(t, 465, SMTPPort)
	assert.True(t, SMTPSSLEnabled)
	assert.True(t, SMTPStartTLSEnabled)
	assert.True(t, SMTPInsecureSkipVerify)
	assert.Equal(t, "account@example.com", SMTPAccount)
	assert.Equal(t, "sender@example.com", SMTPFrom)
	assert.Equal(t, "secret", SMTPToken)
	assert.True(t, SMTPForceAuthLogin)
}

func TestInitSMTPSettingsFromEnvPreservesExistingValuesWhenUnset(t *testing.T) {
	for _, key := range []string{
		"SMTP_SERVER",
		"SMTP_PORT",
		"SMTP_SSL_ENABLED",
		"SMTP_STARTTLS_ENABLE",
		"SMTP_STARTTLS_ENABLED",
		"SMTP_INSECURE_SKIP_VERIFY",
		"SMTP_TLS_INSECURE_SKIP_VERIFY",
		"SMTP_ACCOUNT",
		"SMTP_FROM",
		"SMTP_TOKEN",
		"SMTP_FORCE_AUTH_LOGIN",
	} {
		t.Setenv(key, "")
	}
	SMTPServer = "smtp.example.com"
	SMTPPort = 2525
	SMTPSSLEnabled = true
	SMTPStartTLSEnabled = true
	SMTPInsecureSkipVerify = true
	SMTPAccount = "account@example.com"
	SMTPFrom = "sender@example.com"
	SMTPToken = "secret"
	SMTPForceAuthLogin = true

	initSMTPSettingsFromEnv()

	require.Equal(t, "smtp.example.com", SMTPServer)
	require.Equal(t, 2525, SMTPPort)
	require.True(t, SMTPSSLEnabled)
	require.True(t, SMTPStartTLSEnabled)
	require.True(t, SMTPInsecureSkipVerify)
	require.Equal(t, "account@example.com", SMTPAccount)
	require.Equal(t, "sender@example.com", SMTPFrom)
	require.Equal(t, "secret", SMTPToken)
	require.True(t, SMTPForceAuthLogin)
}
