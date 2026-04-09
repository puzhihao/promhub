package alerting

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/puzhihao/promhub/pkg/db"
	"github.com/puzhihao/promhub/pkg/db/model"
	"github.com/puzhihao/promhub/pkg/logging"
)

type Notifier struct {
	factory db.ShareDaoFactory
}

func NewNotifier(factory db.ShareDaoFactory) *Notifier {
	return &Notifier{factory: factory}
}

type receiverPayload struct {
	Status              string            `json:"status"`
	Alert               string            `json:"alert"`
	VirtualDatasource   string            `json:"virtual_datasource"`
	VirtualDatasourceID uint64            `json:"virtual_datasource_id"`
	Fingerprint         string            `json:"fingerprint"`
	Value               string            `json:"value"`
	Labels              map[string]string `json:"labels"`
	Annotations         map[string]string `json:"annotations"`
	StartsAt            string            `json:"starts_at,omitempty"`
	EndsAt              string            `json:"ends_at,omitempty"`
	SentAt              string            `json:"sent_at"`
}

func (n *Notifier) NotifyEvent(ctx context.Context, virtualDatasource *model.VirtualDatasource, rule *model.AlertRule, instance *model.AlertInstance, eventType string) {
	if eventType != model.AlertEventFiring && eventType != model.AlertEventResolved {
		return
	}
	receivers, err := n.factory.AlertReceiver().ListByVirtualDatasource(ctx, virtualDatasource.ID)
	if err != nil {
		logging.Errorf("list alert receivers failed virtual_datasource_id=%d err=%v", virtualDatasource.ID, err)
		return
	}
	if len(receivers) == 0 {
		return
	}

	labels, err := decodeJSONStringMap(instance.LabelsJSON)
	if err != nil {
		logging.Errorf("decode alert labels failed rule_id=%d fingerprint=%s err=%v", rule.ID, instance.Fingerprint, err)
		return
	}
	annotations, err := decodeJSONStringMap(instance.AnnotationsJSON)
	if err != nil {
		logging.Errorf("decode alert annotations failed rule_id=%d fingerprint=%s err=%v", rule.ID, instance.Fingerprint, err)
		return
	}

	payload := receiverPayload{
		Status:              eventType,
		Alert:               rule.Alert,
		VirtualDatasource:   virtualDatasource.Name,
		VirtualDatasourceID: virtualDatasource.ID,
		Fingerprint:         instance.Fingerprint,
		Value:               instance.Value,
		Labels:              labels,
		Annotations:         annotations,
		SentAt:              time.Now().Format(time.RFC3339),
	}
	if instance.ActiveAt != nil {
		payload.StartsAt = instance.ActiveAt.Format(time.RFC3339)
	}
	if instance.ResolvedAt != nil {
		payload.EndsAt = instance.ResolvedAt.Format(time.RFC3339)
	}

	for _, receiver := range receivers {
		if eventType == model.AlertEventResolved && !receiver.SendResolved {
			continue
		}
		if err := n.sendReceiver(ctx, receiver, payload); err != nil {
			logging.Errorf("send alert notification failed receiver_id=%d receiver_name=%q rule_id=%d alert=%q event=%s err=%v",
				receiver.ID, receiver.Name, rule.ID, rule.Alert, eventType, err)
			continue
		}
		logging.Infof("alert notification sent receiver_id=%d receiver_name=%q rule_id=%d alert=%q event=%s",
			receiver.ID, receiver.Name, rule.ID, rule.Alert, eventType)
	}
}

func (n *Notifier) sendReceiver(ctx context.Context, receiver *model.AlertReceiver, payload receiverPayload) error {
	switch receiver.Type {
	case model.AlertReceiverTypeWebhook:
		return n.sendWebhook(ctx, receiver, payload)
	case model.AlertReceiverTypeWeCom:
		return n.sendWeCom(ctx, receiver, payload)
	case model.AlertReceiverTypeDingTalk:
		return n.sendDingTalk(ctx, receiver, payload)
	default:
		return fmt.Errorf("unsupported alert receiver type %q", receiver.Type)
	}
}

func (n *Notifier) sendWebhook(ctx context.Context, receiver *model.AlertReceiver, payload receiverPayload) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, cancel, err := n.newJSONRequest(ctx, receiver, receiver.WebhookURL, body)
	if err != nil {
		return err
	}
	defer cancel()

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &webhookStatusError{StatusCode: resp.StatusCode}
	}
	return nil
}

func (n *Notifier) sendWeCom(ctx context.Context, receiver *model.AlertReceiver, payload receiverPayload) error {
	body, err := n.buildWeComBody(receiver, payload)
	if err != nil {
		return err
	}
	req, cancel, err := n.newJSONRequest(ctx, receiver, receiver.WebhookURL, body)
	if err != nil {
		return err
	}
	defer cancel()

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &webhookStatusError{StatusCode: resp.StatusCode}
	}
	var result struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := decodeJSONResponse(resp.Body, &result); err != nil {
		return fmt.Errorf("invalid wecom response: %w", err)
	}
	if result.ErrCode != 0 {
		return &wecomResponseError{ErrCode: result.ErrCode, ErrMsg: result.ErrMsg}
	}
	return nil
}

func (n *Notifier) sendDingTalk(ctx context.Context, receiver *model.AlertReceiver, payload receiverPayload) error {
	body, err := n.buildDingTalkBody(receiver, payload)
	if err != nil {
		return err
	}
	targetURL, err := buildDingTalkURL(receiver.WebhookURL, receiver.Secret)
	if err != nil {
		return err
	}
	req, cancel, err := n.newJSONRequest(ctx, receiver, targetURL, body)
	if err != nil {
		return err
	}
	defer cancel()

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &webhookStatusError{StatusCode: resp.StatusCode}
	}
	var result struct {
		ErrCode int64  `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := decodeJSONResponse(resp.Body, &result); err != nil {
		return fmt.Errorf("invalid dingtalk response: %w", err)
	}
	if result.ErrCode != 0 {
		return &dingTalkResponseError{ErrCode: result.ErrCode, ErrMsg: result.ErrMsg}
	}
	return nil
}

func (n *Notifier) buildWeComBody(receiver *model.AlertReceiver, payload receiverPayload) ([]byte, error) {
	messageType := receiver.MessageType
	if messageType == "" {
		messageType = model.AlertReceiverMessageTypeMarkdown
	}
	switch messageType {
	case model.AlertReceiverMessageTypeText:
		return json.Marshal(map[string]interface{}{
			"msgtype": "text",
			"text": map[string]interface{}{
				"content":               renderWeComText(payload),
				"mentioned_list":        decodeStringSlice(receiver.MentionedList),
				"mentioned_mobile_list": decodeStringSlice(receiver.MentionedMobileList),
			},
		})
	case model.AlertReceiverMessageTypeMarkdown:
		return json.Marshal(map[string]interface{}{
			"msgtype": "markdown",
			"markdown": map[string]interface{}{
				"content": renderWeComMarkdown(payload),
			},
		})
	default:
		return nil, fmt.Errorf("unsupported wecom message_type %q", messageType)
	}
}

func (n *Notifier) buildDingTalkBody(receiver *model.AlertReceiver, payload receiverPayload) ([]byte, error) {
	messageType := receiver.MessageType
	if messageType == "" {
		messageType = model.AlertReceiverMessageTypeMarkdown
	}
	atMobiles := decodeStringSlice(receiver.MentionedMobileList)
	isAtAll := hasAtAll(decodeStringSlice(receiver.MentionedList), atMobiles)
	switch messageType {
	case model.AlertReceiverMessageTypeText:
		return json.Marshal(map[string]interface{}{
			"msgtype": "text",
			"text": map[string]interface{}{
				"content": renderDingTalkText(payload),
			},
			"at": map[string]interface{}{
				"atMobiles": atMobiles,
				"isAtAll":   isAtAll,
			},
		})
	case model.AlertReceiverMessageTypeMarkdown:
		return json.Marshal(map[string]interface{}{
			"msgtype": "markdown",
			"markdown": map[string]interface{}{
				"title": renderDingTalkTitle(payload),
				"text":  renderDingTalkMarkdown(payload),
			},
			"at": map[string]interface{}{
				"atMobiles": atMobiles,
				"isAtAll":   isAtAll,
			},
		})
	default:
		return nil, fmt.Errorf("unsupported dingtalk message_type %q", messageType)
	}
}

func (n *Notifier) newJSONRequest(ctx context.Context, receiver *model.AlertReceiver, targetURL string, body []byte) (*http.Request, context.CancelFunc, error) {
	timeout := time.Duration(receiver.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, targetURL, bytes.NewReader(body))
	if err != nil {
		cancel()
		return nil, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	return req, cancel, nil
}

func buildDingTalkURL(baseURL string, secret string) (string, error) {
	if strings.TrimSpace(secret) == "" {
		return baseURL, nil
	}
	ts := strconv.FormatInt(time.Now().UnixMilli(), 10)
	mac := hmac.New(sha256.New, []byte(secret))
	if _, err := mac.Write([]byte(ts + "\n" + secret)); err != nil {
		return "", err
	}
	sign := url.QueryEscape(base64.StdEncoding.EncodeToString(mac.Sum(nil)))
	parsed, err := url.Parse(baseURL)
	if err != nil {
		return "", err
	}
	query := parsed.Query()
	query.Set("timestamp", ts)
	query.Set("sign", sign)
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}

func renderWeComMarkdown(payload receiverPayload) string {
	statusText := "告警触发"
	colorTag := "warning"
	if payload.Status == model.AlertEventResolved {
		statusText = "告警恢复"
		colorTag = "info"
	}
	lines := []string{
		fmt.Sprintf("<font color=\"%s\">%s</font>", colorTag, statusText),
		fmt.Sprintf(">Alert: <font color=\"comment\">%s</font>", payload.Alert),
		fmt.Sprintf(">数据源: <font color=\"comment\">%s(%d)</font>", payload.VirtualDatasource, payload.VirtualDatasourceID),
		fmt.Sprintf(">指纹: <font color=\"comment\">%s</font>", payload.Fingerprint),
		fmt.Sprintf(">当前值: <font color=\"comment\">%s</font>", payload.Value),
	}
	if payload.StartsAt != "" {
		lines = append(lines, fmt.Sprintf(">开始时间: <font color=\"comment\">%s</font>", payload.StartsAt))
	}
	if payload.EndsAt != "" {
		lines = append(lines, fmt.Sprintf(">恢复时间: <font color=\"comment\">%s</font>", payload.EndsAt))
	}
	lines = append(lines, ">Labels:")
	lines = append(lines, renderMapLines(payload.Labels)...)
	if len(payload.Annotations) > 0 {
		lines = append(lines, ">Annotations:")
		lines = append(lines, renderMapLines(payload.Annotations)...)
	}
	return strings.Join(lines, "\n")
}

func renderWeComText(payload receiverPayload) string {
	statusText := "告警触发"
	if payload.Status == model.AlertEventResolved {
		statusText = "告警恢复"
	}
	lines := []string{
		statusText,
		"Alert: " + payload.Alert,
		fmt.Sprintf("数据源: %s(%d)", payload.VirtualDatasource, payload.VirtualDatasourceID),
		"指纹: " + payload.Fingerprint,
		"当前值: " + payload.Value,
	}
	if payload.StartsAt != "" {
		lines = append(lines, "开始时间: "+payload.StartsAt)
	}
	if payload.EndsAt != "" {
		lines = append(lines, "恢复时间: "+payload.EndsAt)
	}
	lines = append(lines, "Labels:")
	lines = append(lines, renderMapPlainLines(payload.Labels)...)
	if len(payload.Annotations) > 0 {
		lines = append(lines, "Annotations:")
		lines = append(lines, renderMapPlainLines(payload.Annotations)...)
	}
	return strings.Join(lines, "\n")
}

func renderDingTalkTitle(payload receiverPayload) string {
	statusText := "告警触发"
	if payload.Status == model.AlertEventResolved {
		statusText = "告警恢复"
	}
	return fmt.Sprintf("%s: %s", statusText, payload.Alert)
}

func renderDingTalkMarkdown(payload receiverPayload) string {
	statusText := "告警触发"
	if payload.Status == model.AlertEventResolved {
		statusText = "告警恢复"
	}
	lines := []string{
		fmt.Sprintf("### %s", statusText),
		fmt.Sprintf("- Alert: `%s`", payload.Alert),
		fmt.Sprintf("- 数据源: `%s(%d)`", payload.VirtualDatasource, payload.VirtualDatasourceID),
		fmt.Sprintf("- 指纹: `%s`", payload.Fingerprint),
		fmt.Sprintf("- 当前值: `%s`", payload.Value),
	}
	if payload.StartsAt != "" {
		lines = append(lines, fmt.Sprintf("- 开始时间: `%s`", payload.StartsAt))
	}
	if payload.EndsAt != "" {
		lines = append(lines, fmt.Sprintf("- 恢复时间: `%s`", payload.EndsAt))
	}
	lines = append(lines, "", "#### Labels")
	lines = append(lines, renderDingTalkMapLines(payload.Labels)...)
	if len(payload.Annotations) > 0 {
		lines = append(lines, "", "#### Annotations")
		lines = append(lines, renderDingTalkMapLines(payload.Annotations)...)
	}
	return strings.Join(lines, "\n")
}

func renderDingTalkText(payload receiverPayload) string {
	statusText := "告警触发"
	if payload.Status == model.AlertEventResolved {
		statusText = "告警恢复"
	}
	lines := []string{
		statusText,
		"Alert: " + payload.Alert,
		fmt.Sprintf("数据源: %s(%d)", payload.VirtualDatasource, payload.VirtualDatasourceID),
		"指纹: " + payload.Fingerprint,
		"当前值: " + payload.Value,
	}
	if payload.StartsAt != "" {
		lines = append(lines, "开始时间: "+payload.StartsAt)
	}
	if payload.EndsAt != "" {
		lines = append(lines, "恢复时间: "+payload.EndsAt)
	}
	lines = append(lines, "Labels:")
	lines = append(lines, renderMapPlainLines(payload.Labels)...)
	if len(payload.Annotations) > 0 {
		lines = append(lines, "Annotations:")
		lines = append(lines, renderMapPlainLines(payload.Annotations)...)
	}
	return strings.Join(lines, "\n")
}

func renderMapLines(values map[string]string) []string {
	keys := sortedKeys(values)
	lines := make([]string, 0, len(keys))
	for _, key := range keys {
		lines = append(lines, fmt.Sprintf(">`%s=%s`", key, values[key]))
	}
	return lines
}

func renderDingTalkMapLines(values map[string]string) []string {
	keys := sortedKeys(values)
	lines := make([]string, 0, len(keys))
	for _, key := range keys {
		lines = append(lines, fmt.Sprintf("- `%s=%s`", key, values[key]))
	}
	return lines
}

func renderMapPlainLines(values map[string]string) []string {
	keys := sortedKeys(values)
	lines := make([]string, 0, len(keys))
	for _, key := range keys {
		lines = append(lines, fmt.Sprintf("%s=%s", key, values[key]))
	}
	return lines
}

func sortedKeys(values map[string]string) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func decodeStringSlice(value string) []string {
	if strings.TrimSpace(value) == "" {
		return []string{}
	}
	var result []string
	if err := json.Unmarshal([]byte(value), &result); err != nil {
		return []string{}
	}
	return result
}

func hasAtAll(mentionedList []string, mentionedMobiles []string) bool {
	for _, item := range mentionedList {
		if strings.TrimSpace(item) == "all" {
			return true
		}
	}
	for _, item := range mentionedMobiles {
		if strings.TrimSpace(item) == "all" {
			return true
		}
	}
	return false
}

func decodeJSONResponse(body io.Reader, out interface{}) error {
	data, err := io.ReadAll(body)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, out); err != nil {
		return err
	}
	return nil
}

type webhookStatusError struct {
	StatusCode int
}

func (e *webhookStatusError) Error() string {
	return fmt.Sprintf("webhook returned non-2xx status: %d %s", e.StatusCode, http.StatusText(e.StatusCode))
}

type wecomResponseError struct {
	ErrCode int
	ErrMsg  string
}

func (e *wecomResponseError) Error() string {
	return fmt.Sprintf("wecom returned errcode=%d errmsg=%q", e.ErrCode, e.ErrMsg)
}

type dingTalkResponseError struct {
	ErrCode int64
	ErrMsg  string
}

func (e *dingTalkResponseError) Error() string {
	return fmt.Sprintf("dingtalk returned errcode=%d errmsg=%q", e.ErrCode, e.ErrMsg)
}
