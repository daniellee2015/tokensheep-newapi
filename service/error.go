package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	taskdto "github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/relaykit/types"
)

func MidjourneyErrorWrapper(code int, desc string) *taskdto.MidjourneyResponse {
	return &taskdto.MidjourneyResponse{
		Code:        code,
		Description: desc,
	}
}

func MidjourneyErrorWithStatusCodeWrapper(code int, desc string, statusCode int) *taskdto.MidjourneyResponseWithStatusCode {
	return &taskdto.MidjourneyResponseWithStatusCode{
		StatusCode: statusCode,
		Response:   *MidjourneyErrorWrapper(code, desc),
	}
}

//// OpenAIErrorWrapper wraps an error into an OpenAIErrorWithStatusCode
//func OpenAIErrorWrapper(err error, code string, statusCode int) *dto.OpenAIErrorWithStatusCode {
//	text := err.Error()
//	lowerText := strings.ToLower(text)
//	if !strings.HasPrefix(lowerText, "get file base64 from url") && !strings.HasPrefix(lowerText, "mime type is not supported") {
//		if strings.Contains(lowerText, "post") || strings.Contains(lowerText, "dial") || strings.Contains(lowerText, "http") {
//			common.SysLog(fmt.Sprintf("error: %s", text))
//			text = "请求上游地址失败"
//		}
//	}
//	openAIError := dto.OpenAIError{
//		Message: text,
//		Type:    "new_api_error",
//		Code:    code,
//	}
//	return &dto.OpenAIErrorWithStatusCode{
//		Error:      openAIError,
//		StatusCode: statusCode,
//	}
//}
//
//func OpenAIErrorWrapperLocal(err error, code string, statusCode int) *dto.OpenAIErrorWithStatusCode {
//	openaiErr := OpenAIErrorWrapper(err, code, statusCode)
//	openaiErr.LocalError = true
//	return openaiErr
//}

func ClaudeErrorWrapper(err error, code string, statusCode int) *dto.ClaudeErrorWithStatusCode {
	text := err.Error()
	lowerText := strings.ToLower(text)
	if !strings.HasPrefix(lowerText, "get file base64 from url") {
		if strings.Contains(lowerText, "post") || strings.Contains(lowerText, "dial") || strings.Contains(lowerText, "http") {
			common.SysLog(fmt.Sprintf("error: %s", text))
			text = "请求上游地址失败"
		}
	}
	errType := "invalid_request_error"
	switch statusCode {
	case http.StatusNotFound:
		errType = "not_found_error"
	case http.StatusUnauthorized:
		errType = "authentication_error"
	case http.StatusForbidden:
		errType = "permission_error"
	case http.StatusTooManyRequests:
		errType = "rate_limit_error"
	case http.StatusServiceUnavailable:
		errType = "overloaded_error"
	case http.StatusBadRequest:
		errType = "invalid_request_error"
	default:
		if statusCode >= 500 {
			errType = "api_error"
		}
	}
	claudeError := types.ClaudeError{
		Message: text,
		Type:    errType,
	}
	return &dto.ClaudeErrorWithStatusCode{
		Error:      claudeError,
		StatusCode: statusCode,
	}
}

func ClaudeErrorWrapperLocal(err error, code string, statusCode int) *dto.ClaudeErrorWithStatusCode {
	claudeErr := ClaudeErrorWrapper(err, code, statusCode)
	claudeErr.LocalError = true
	return claudeErr
}

func RelayErrorHandler(ctx context.Context, resp *http.Response, showBodyWhenFail bool) (newApiErr *types.NewAPIError) {
	return relayErrorHandlerAt(ctx, resp, showBodyWhenFail, time.Now())
}

func relayErrorHandlerAt(ctx context.Context, resp *http.Response, showBodyWhenFail bool, now time.Time) (newApiErr *types.NewAPIError) {
	retryAfter := parseUpstreamRetryAfter(resp.Header.Get("Retry-After"), now)
	var responseBodyText string
	defer func() {
		if newApiErr != nil {
			if errorCode := classifyUpstreamBody(resp.StatusCode, responseBodyText); errorCode != "" {
				newApiErr.UpstreamClassification = errorCode
			}
			if retryAfter <= 0 && IsModelCapacityError(newApiErr) {
				retryAfter = time.Second
			}
			newApiErr.SetRetryAfter(retryAfter)
		}
	}()
	newApiErr = types.InitOpenAIError(types.ErrorCodeBadResponseStatusCode, resp.StatusCode)

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return
	}
	CloseResponseBodyGracefully(resp)
	var errResponse dto.GeneralErrorResponse
	responseBodyText = string(responseBody)
	responseBodyPreview := common.LocalLogPreview(responseBodyText)
	buildErrWithBody := func(message string) error {
		if message == "" {
			return fmt.Errorf("bad response status code %d, body: %s", resp.StatusCode, responseBodyText)
		}
		return fmt.Errorf("bad response status code %d, message: %s, body: %s", resp.StatusCode, message, responseBodyText)
	}

	err = common.Unmarshal(responseBody, &errResponse)
	if err != nil {
		if showBodyWhenFail {
			newApiErr.Err = buildErrWithBody("")
		} else {
			logger.LogError(ctx, fmt.Sprintf("bad response status code %d, body: %s", resp.StatusCode, responseBodyPreview))
			newApiErr.Err = fmt.Errorf("bad response status code %d", resp.StatusCode)
		}
		return
	}

	if common.GetJsonType(errResponse.Error) == "object" {
		// General format error (OpenAI, Anthropic, Gemini, etc.)
		oaiError := errResponse.TryToOpenAIError()
		if oaiError != nil {
			newApiErr = types.WithOpenAIError(*oaiError, resp.StatusCode)
			if showBodyWhenFail {
				newApiErr.Err = buildErrWithBody(newApiErr.Error())
			}
			return
		}
	}
	message := errResponse.ToMessage()
	if message == "" {
		// The body parsed as JSON but carried no usable error message; log the
		// raw body so the upstream failure remains diagnosable.
		logger.LogError(ctx, fmt.Sprintf("bad response status code %d with empty error message, body: %s", resp.StatusCode, responseBodyPreview))
	}
	newApiErr = types.NewOpenAIError(errors.New(message), types.ErrorCodeBadResponseStatusCode, resp.StatusCode)
	if showBodyWhenFail {
		newApiErr.Err = buildErrWithBody(newApiErr.Error())
	}
	return
}

func parseUpstreamRetryAfter(value string, now time.Time) time.Duration {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0
	}
	if seconds, errParse := strconv.ParseInt(value, 10, 64); errParse == nil {
		if seconds <= 0 || seconds > int64((30*24*time.Hour)/time.Second) {
			return 0
		}
		return time.Duration(seconds) * time.Second
	}
	retryAt, errParse := http.ParseTime(value)
	if errParse != nil {
		return 0
	}
	retryAfter := retryAt.Sub(now)
	if retryAfter <= 0 || retryAfter > 30*24*time.Hour {
		return 0
	}
	return retryAfter
}

const (
	publicInvalidRequestMessage     = "Invalid request"
	publicRateLimitMessage          = "Rate limit exceeded. Retry later."
	publicAuthenticationMessage     = "Provider authentication failed."
	publicForbiddenMessage          = "The provider denied permission for this request."
	publicQuotaMessage              = "Quota exhausted. Retry after the quota reset window."
	publicResourceMessage           = "Resource limit reached. Retry later."
	publicInterruptedMessage        = "The response was interrupted before completion."
	publicModelCapacityMessage      = "Model capacity is temporarily unavailable. Retry later or use another model."
	publicBadGatewayMessage         = "Gateway error. Retry later."
	publicTimeoutMessage            = "Request timed out. Retry later."
	publicClientClosedMessage       = "Request was closed before completion."
	publicAccountVerificationMsg    = "Account verification is required before this request can continue."
	publicServiceUnavailableMessage = "Service temporarily unavailable"
)

// IsUpstreamModelUnavailable recognizes CPA's empty model registry response.
// Both its structured code and specific message are required: generic model
// validation errors must remain client errors and must not gain retries.
func IsUpstreamModelUnavailable(err *types.NewAPIError) bool {
	if err == nil || err.StatusCode != http.StatusBadRequest || err.GetErrorCode() != types.ErrorCode("model_not_found") {
		return false
	}
	upstream, ok := err.RelayError.(types.OpenAIError)
	if !ok {
		return false
	}
	message := strings.TrimSpace(upstream.Message)
	const prefix = "unknown provider for model "
	return strings.HasPrefix(message, prefix) && strings.TrimSpace(strings.TrimPrefix(message, prefix)) != ""
}

// IsModelCapacityError recognizes provider capacity exhaustion. Capacity may
// arrive as 429 or 503; a plain rate limit must not be classified as capacity.
func IsModelCapacityError(err *types.NewAPIError) bool {
	if err == nil || (err.StatusCode != http.StatusTooManyRequests && err.StatusCode != http.StatusServiceUnavailable) {
		return false
	}
	return upstreamErrorClassification(err) == types.ErrorCodeModelCapacityExhausted
}

func IsQuotaExhaustionError(err *types.NewAPIError) bool {
	if err == nil || err.StatusCode != http.StatusTooManyRequests {
		return false
	}
	return upstreamErrorClassification(err) == types.ErrorCodeQuotaExhausted
}

func IsResourceExhaustionError(err *types.NewAPIError) bool {
	return err != nil && err.StatusCode == http.StatusTooManyRequests &&
		upstreamErrorClassification(err) == types.ErrorCodeResourceExhausted
}

func IsRateLimitError(err *types.NewAPIError) bool {
	return err != nil && err.StatusCode == http.StatusTooManyRequests &&
		!IsQuotaExhaustionError(err) && !IsModelCapacityError(err) && !IsResourceExhaustionError(err)
}

func IsClientClosedError(err *types.NewAPIError) bool {
	return err != nil && err.StatusCode == 499
}

func IsAccountVerificationError(err *types.NewAPIError) bool {
	if err == nil || err.StatusCode != http.StatusForbidden {
		return false
	}
	return upstreamErrorClassification(err) == types.ErrorCodeAccountVerification
}

func IsModelUnavailableError(err *types.NewAPIError) bool {
	if err == nil || err.StatusCode != http.StatusNotFound {
		return false
	}
	lower := strings.ToLower(err.Error())
	return strings.Contains(lower, "requested model or endpoint is unavailable") ||
		strings.Contains(lower, "model not found") ||
		strings.Contains(lower, "model_unavailable")
}

func IsUpstreamTimeoutError(err *types.NewAPIError) bool {
	if err == nil {
		return false
	}
	return err.StatusCode == http.StatusRequestTimeout ||
		err.StatusCode == http.StatusGatewayTimeout ||
		(err.StatusCode == 598 && upstreamErrorClassification(err) == types.ErrorCodeUpstreamTimeout)
}

// ClassifyUpstreamError groups the failure by cause for retry policy and
// administrator diagnostics. It never replaces the provider status or code.
func ClassifyUpstreamError(err *types.NewAPIError) string {
	if err == nil {
		return "unknown"
	}
	if IsAccountVerificationError(err) || err.StatusCode == http.StatusUnauthorized {
		return "account"
	}
	if err.StatusCode == http.StatusForbidden {
		return "permission"
	}
	if IsModelUnavailableError(err) {
		return "model"
	}
	if IsQuotaExhaustionError(err) {
		return "quota"
	}
	if IsResourceExhaustionError(err) {
		return "resource_exhausted"
	}
	if IsModelCapacityError(err) {
		return "model_capacity"
	}
	if IsClientClosedError(err) {
		return "client_closed"
	}
	if IsUpstreamTimeoutError(err) {
		return "timeout"
	}
	if err.StatusCode == 598 || upstreamErrorClassification(err) == types.ErrorCodeUpstreamInterrupted {
		return "transport"
	}
	if IsRateLimitError(err) {
		return "rate_limit"
	}
	if err.StatusCode >= http.StatusBadRequest && err.StatusCode < http.StatusInternalServerError {
		return "request"
	}
	if err.StatusCode >= http.StatusInternalServerError {
		return "gateway"
	}
	return "unknown"
}

func isModelCapacityMessage(rawMessage string) bool {
	lower := strings.ToLower(rawMessage)
	return strings.Contains(lower, "model_capacity_exhausted") ||
		strings.Contains(lower, "no capacity available for model") ||
		strings.Contains(lower, "model capacity exhausted") ||
		(strings.Contains(lower, "model") && strings.Contains(lower, "temporarily unavailable") && strings.Contains(lower, "retry in 1s"))
}

// upstreamErrorClassification prefers the classification captured from the
// upstream body, then falls back to the provider code or message so errors
// built outside RelayErrorHandler still classify consistently.
func upstreamErrorClassification(err *types.NewAPIError) types.ErrorCode {
	if err.UpstreamClassification != "" {
		return err.UpstreamClassification
	}
	// Some adaptors carry the provider reason in code rather than message.
	if code := classifyUpstreamBody(err.StatusCode, string(err.GetErrorCode())); code != "" {
		return code
	}
	return classifyUpstreamBody(err.StatusCode, err.Error())
}

func classifyUpstreamBody(statusCode int, rawBody string) types.ErrorCode {
	// Extract only error fields. Echoed request content or metadata must not
	// decide whether a provider error is an account failure or a quota failure.
	var envelope struct {
		Error struct {
			Message string          `json:"message"`
			Status  string          `json:"status"`
			Code    json.RawMessage `json:"code"`
			Details []struct {
				Reason string `json:"reason"`
			} `json:"details"`
		} `json:"error"`
	}
	if common.Unmarshal([]byte(rawBody), &envelope) == nil &&
		(envelope.Error.Message != "" || envelope.Error.Status != "" || len(envelope.Error.Details) > 0) {
		rawBody = envelope.Error.Message + " " + envelope.Error.Status
		var code string
		if common.Unmarshal(envelope.Error.Code, &code) == nil {
			rawBody += " " + code
		}
		for _, detail := range envelope.Error.Details {
			rawBody += " " + detail.Reason
		}
	}
	if statusCode == http.StatusTooManyRequests || statusCode == http.StatusServiceUnavailable {
		if isModelCapacityMessage(rawBody) {
			return types.ErrorCodeModelCapacityExhausted
		}
	}
	if statusCode == http.StatusForbidden && isAccountVerificationMessage(rawBody) {
		return types.ErrorCodeAccountVerification
	}
	lower := strings.ToLower(rawBody)
	if statusCode >= 500 && strings.Contains(lower, "upstream_stream_break") {
		return types.ErrorCodeUpstreamInterrupted
	}
	if statusCode == http.StatusTooManyRequests {
		if isQuotaMessage(rawBody) {
			return types.ErrorCodeQuotaExhausted
		}
		if strings.Contains(lower, "rate_limit_exceeded") {
			return types.ErrorCodeRateLimitExceeded
		}
		if strings.Contains(lower, "resource has been exhausted") || strings.Contains(lower, "resource_exhausted") {
			return types.ErrorCodeResourceExhausted
		}
	}
	if statusCode == 598 {
		if strings.Contains(lower, "unexpected eof") || strings.Contains(lower, "response interrupted") {
			return types.ErrorCodeUpstreamInterrupted
		}
		if strings.Contains(lower, "timeout") || strings.Contains(lower, "timed out") || strings.Contains(lower, "deadline exceeded") {
			return types.ErrorCodeUpstreamTimeout
		}
	}
	return ""
}

func isQuotaMessage(rawMessage string) bool {
	lower := strings.ToLower(rawMessage)
	return strings.Contains(lower, "individual quota reached") ||
		strings.Contains(lower, "quota exhausted") ||
		strings.Contains(lower, "quota_exhausted") ||
		strings.Contains(lower, "quota reached")
}

func isAccountVerificationMessage(rawMessage string) bool {
	lower := strings.ToLower(rawMessage)
	return strings.Contains(lower, "validation_required") ||
		strings.Contains(lower, "validation required") ||
		strings.Contains(lower, "verify your account") ||
		strings.Contains(lower, "account verification") ||
		strings.Contains(lower, "verify your identity")
}

func isKnownUpstreamClassification(code types.ErrorCode) bool {
	switch code {
	case types.ErrorCodeModelCapacityExhausted,
		types.ErrorCodeAccountVerification,
		types.ErrorCodeQuotaExhausted,
		types.ErrorCodeResourceExhausted,
		types.ErrorCodeRateLimitExceeded,
		types.ErrorCodeUpstreamTimeout,
		types.ErrorCodeUpstreamInterrupted:
		return true
	}
	return false
}

// PublicUpstreamError rebuilds the public envelope. Request error messages
// and bad-gateway messages preserve provider guidance after filtering private
// details. Retry and diagnostics use the original error.
func PublicUpstreamError(upstreamErr *types.NewAPIError) *types.NewAPIError {
	if upstreamErr == nil {
		return nil
	}

	// Error() may append provider metadata for diagnostics. Only the actual
	// message may be preserved in a public request error.
	rawMessage := upstreamErr.Error()
	switch relayError := upstreamErr.RelayError.(type) {
	case types.OpenAIError:
		rawMessage = relayError.Message
		if len(relayError.Metadata) > 0 {
			// WithOpenAIError appends OpenRouter metadata to the diagnostic
			// message. Remove that exact suffix, not arbitrary user text.
			rawMessage = strings.TrimSuffix(rawMessage, " ("+string(relayError.Metadata)+")")
		}
	case types.ClaudeError:
		rawMessage = relayError.Message
	}
	statusCode, message, code := publicUpstreamErrorPolicy(upstreamErr.StatusCode, rawMessage, upstreamErrorClassification(upstreamErr))
	if IsUpstreamModelUnavailable(upstreamErr) {
		statusCode, message, code = http.StatusServiceUnavailable, publicServiceUnavailableMessage, types.ErrorCodeServiceUnavailable
	}
	publicErr := types.NewOpenAIError(errors.New(message), code, statusCode, types.ErrOptionWithSkipRetry())
	publicErr.SetRetryAfter(upstreamErr.RetryAfter())
	return publicErr
}

// PublicUpstreamTaskError applies the same trust boundary to task endpoints.
func PublicUpstreamTaskError(upstreamErr *taskdto.TaskError) *taskdto.TaskError {
	if upstreamErr == nil {
		return nil
	}

	statusCode, message, code := publicUpstreamErrorPolicy(upstreamErr.StatusCode, upstreamErr.Message, types.ErrorCode(upstreamErr.Code))
	return &taskdto.TaskError{
		Code:       string(code),
		Message:    message,
		StatusCode: statusCode,
		Error:      errors.New(message),
	}
}

// EmbeddedUpstreamError detects an error envelope returned with a successful
// HTTP status. Callers must invoke it before copying a JSON-capable upstream
// body to the downstream writer.
func EmbeddedUpstreamError(responseBody []byte) *types.NewAPIError {
	var errResponse dto.GeneralErrorResponse
	if err := common.Unmarshal(responseBody, &errResponse); err != nil {
		return nil
	}
	if openAIError := errResponse.TryToOpenAIError(); openAIError != nil {
		return types.WithOpenAIError(*openAIError, http.StatusInternalServerError)
	}
	message := errResponse.ToMessage()
	if message == "" {
		return nil
	}
	return types.NewOpenAIError(errors.New(message), types.ErrorCodeBadResponse, http.StatusInternalServerError)
}

func publicUpstreamErrorPolicy(statusCode int, rawMessage string, classification types.ErrorCode) (int, string, types.ErrorCode) {
	errorCode := classification
	if !isKnownUpstreamClassification(errorCode) {
		errorCode = classifyUpstreamBody(statusCode, rawMessage)
	}
	if statusCode == 499 {
		return 499, publicClientClosedMessage, types.ErrorCodeClientClosedRequest
	}
	if statusCode == 598 {
		switch errorCode {
		case types.ErrorCodeUpstreamInterrupted:
			return http.StatusBadGateway, publicInterruptedMessage, types.ErrorCodeUpstreamInterrupted
		case types.ErrorCodeUpstreamTimeout:
			return http.StatusGatewayTimeout, publicTimeoutMessage, types.ErrorCodeUpstreamTimeout
		}
		return http.StatusBadGateway, publicBadGatewayMessage, types.ErrorCodeUpstreamBadGateway
	}
	if statusCode == http.StatusForbidden &&
		(errorCode == types.ErrorCodeAccountVerification || isAccountVerificationMessage(rawMessage)) {
		return http.StatusForbidden, publicAccountVerificationMsg, types.ErrorCodeAccountVerification
	}
	if (statusCode == http.StatusTooManyRequests || statusCode == http.StatusServiceUnavailable) &&
		errorCode == types.ErrorCodeModelCapacityExhausted {
		return http.StatusServiceUnavailable, publicModelCapacityMessage, types.ErrorCodeModelCapacityExhausted
	}
	if statusCode >= http.StatusBadRequest && statusCode <= 599 &&
		publicRequestRejectionPattern.MatchString(rawMessage) && !privateRequestErrorPattern.MatchString(rawMessage) {
		code := types.ErrorCodeInvalidRequest
		if statusCode >= http.StatusInternalServerError {
			code = types.ErrorCodeServiceUnavailable
		}
		return statusCode, publicProviderErrorMessage(rawMessage, publicInvalidRequestMessage), code
	}
	if statusCode == http.StatusForbidden && publicRequestRejectionPattern.MatchString(rawMessage) {
		// A rejection reason contaminated with operational details stays
		// private instead of being published as a generic permission error.
		return http.StatusServiceUnavailable, publicServiceUnavailableMessage, types.ErrorCodeServiceUnavailable
	}
	if statusCode >= 500 && errorCode == types.ErrorCodeUpstreamInterrupted {
		return http.StatusBadGateway, publicInterruptedMessage, types.ErrorCodeUpstreamInterrupted
	}
	if statusCode == http.StatusRequestTimeout || statusCode == http.StatusGatewayTimeout {
		return statusCode, publicTimeoutMessage, types.ErrorCodeUpstreamTimeout
	}
	if statusCode == http.StatusUnauthorized {
		return http.StatusUnauthorized, publicAuthenticationMessage, types.ErrorCodeUpstreamAuthentication
	}
	if statusCode == http.StatusForbidden {
		return http.StatusForbidden, publicForbiddenMessage, types.ErrorCodeUpstreamForbidden
	}
	if statusCode == http.StatusBadGateway {
		return http.StatusBadGateway, publicProviderErrorMessage(rawMessage, publicServiceUnavailableMessage), types.ErrorCodeBadResponseStatusCode
	}
	switch statusCode {
	case http.StatusBadRequest,
		http.StatusNotFound,
		http.StatusMethodNotAllowed,
		http.StatusConflict,
		http.StatusGone,
		http.StatusRequestEntityTooLarge,
		http.StatusUnsupportedMediaType,
		http.StatusUnprocessableEntity:
		return http.StatusBadRequest, publicRequestErrorMessage(statusCode, rawMessage), types.ErrorCodeInvalidRequest
	case http.StatusTooManyRequests:
		if errorCode == types.ErrorCodeQuotaExhausted {
			return http.StatusTooManyRequests, publicQuotaMessage, types.ErrorCodeQuotaExhausted
		}
		if errorCode == types.ErrorCodeResourceExhausted {
			return http.StatusTooManyRequests, publicResourceMessage, types.ErrorCodeResourceExhausted
		}
		return http.StatusTooManyRequests, publicRateLimitMessage, types.ErrorCodeRateLimitExceeded
	default:
		return http.StatusServiceUnavailable, publicServiceUnavailableMessage, types.ErrorCodeServiceUnavailable
	}
}

func ResetStatusCode(newApiErr *types.NewAPIError, statusCodeMappingStr string) {
	if newApiErr == nil {
		return
	}
	if statusCodeMappingStr == "" || statusCodeMappingStr == "{}" {
		return
	}
	statusCodeMapping := make(map[string]any)
	err := common.Unmarshal([]byte(statusCodeMappingStr), &statusCodeMapping)
	if err != nil {
		return
	}
	if newApiErr.StatusCode == http.StatusOK {
		return
	}
	codeStr := strconv.Itoa(newApiErr.StatusCode)
	if value, ok := statusCodeMapping[codeStr]; ok {
		intCode, ok := parseStatusCodeMappingValue(value)
		if !ok {
			return
		}
		newApiErr.StatusCode = intCode
	}
}

func parseStatusCodeMappingValue(value any) (int, bool) {
	switch v := value.(type) {
	case string:
		if v == "" {
			return 0, false
		}
		statusCode, err := strconv.Atoi(v)
		if err != nil {
			return 0, false
		}
		return statusCode, true
	case float64:
		if v != math.Trunc(v) {
			return 0, false
		}
		return int(v), true
	case int:
		return v, true
	case json.Number:
		statusCode, err := strconv.Atoi(v.String())
		if err != nil {
			return 0, false
		}
		return statusCode, true
	default:
		return 0, false
	}
}

func TaskErrorWrapperLocal(err error, code string, statusCode int) *taskdto.TaskError {
	openaiErr := TaskErrorWrapper(err, code, statusCode)
	openaiErr.LocalError = true
	return openaiErr
}

func TaskErrorWrapper(err error, code string, statusCode int) *taskdto.TaskError {
	text := err.Error()
	text = common.StripNestedRequestIDs(text)
	text = ApplyGlobalErrorMask(text)
	lowerText := strings.ToLower(text)
	if strings.Contains(lowerText, "post") || strings.Contains(lowerText, "dial") || strings.Contains(lowerText, "http") {
		common.SysLog(fmt.Sprintf("error: %s", text))
		//text = "请求上游地址失败"
		text = common.MaskSensitiveInfo(text)
	}
	//避免暴露内部错误
	taskError := &taskdto.TaskError{
		Code:       code,
		Message:    text,
		StatusCode: statusCode,
		Error:      err,
	}

	return taskError
}

// TaskErrorFromAPIError 将 PreConsumeBilling 返回的 NewAPIError 转换为 TaskError。
func TaskErrorFromAPIError(apiErr *types.NewAPIError) *taskdto.TaskError {
	if apiErr == nil {
		return nil
	}
	return &taskdto.TaskError{
		Code:       string(apiErr.GetErrorCode()),
		Message:    apiErr.Err.Error(),
		StatusCode: apiErr.StatusCode,
		Error:      apiErr.Err,
	}
}
