package controller

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/puzhihao/promhub/pkg/db"
	"github.com/puzhihao/promhub/pkg/db/model"
	"github.com/puzhihao/promhub/pkg/types"
)

type AlertReceiverGetter interface {
	AlertReceiver() AlertReceiverInterface
}

type AlertReceiverInterface interface {
	Create(ctx context.Context, req types.CreateAlertReceiverRequest) error
	Get(ctx context.Context, id uint64) (*types.AlertReceiverView, error)
	List(ctx context.Context, req types.ListAlertReceiverRequest) (*types.ListAlertReceiverResponse, error)
	Delete(ctx context.Context, id uint64) error
	Bind(ctx context.Context, virtualDatasourceID uint64, receiverID uint64) error
	Unbind(ctx context.Context, virtualDatasourceID uint64, receiverID uint64) error
}

type AlertReceiverController struct {
	factory db.ShareDaoFactory
}

func NewAlertReceiver(factory db.ShareDaoFactory) *AlertReceiverController {
	return &AlertReceiverController{factory: factory}
}

func (a *AlertReceiverController) Create(ctx context.Context, req types.CreateAlertReceiverRequest) error {
	if req.Type != model.AlertReceiverTypeWebhook && req.Type != model.AlertReceiverTypeWeCom && req.Type != model.AlertReceiverTypeDingTalk {
		return errors.New("alert receiver type is invalid")
	}
	if req.WebhookURL == "" {
		return errors.New("webhook_url is required")
	}
	messageType := req.MessageType
	if messageType == "" {
		messageType = model.AlertReceiverMessageTypeMarkdown
	}
	if req.Type == model.AlertReceiverTypeWebhook {
		messageType = model.AlertReceiverMessageTypeMarkdown
	}
	if req.Type == model.AlertReceiverTypeWeCom && messageType != model.AlertReceiverMessageTypeMarkdown && messageType != model.AlertReceiverMessageTypeText {
		return errors.New("wecom message_type is invalid")
	}
	if req.Type == model.AlertReceiverTypeDingTalk && messageType != model.AlertReceiverMessageTypeMarkdown && messageType != model.AlertReceiverMessageTypeText {
		return errors.New("dingtalk message_type is invalid")
	}
	mentionedList, err := json.Marshal(cleanStringList(req.MentionedList))
	if err != nil {
		return err
	}
	mentionedMobileList, err := json.Marshal(cleanStringList(req.MentionedMobileList))
	if err != nil {
		return err
	}
	return a.factory.AlertReceiver().Create(ctx, &model.AlertReceiver{
		Name:                req.Name,
		Type:                req.Type,
		Enabled:             boolValue(req.Enabled, true),
		WebhookURL:          req.WebhookURL,
		Secret:              strings.TrimSpace(req.Secret),
		SendResolved:        boolValue(req.SendResolved, true),
		TimeoutSeconds:      defaultInt(req.TimeoutSeconds, 10),
		MessageType:         messageType,
		MentionedList:       string(mentionedList),
		MentionedMobileList: string(mentionedMobileList),
	})
}

func (a *AlertReceiverController) Get(ctx context.Context, id uint64) (*types.AlertReceiverView, error) {
	if id == 0 {
		return nil, errors.New("receiver id is required")
	}
	receiver, err := a.factory.AlertReceiver().Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return toAlertReceiverView(receiver), nil
}

func (a *AlertReceiverController) List(ctx context.Context, req types.ListAlertReceiverRequest) (*types.ListAlertReceiverResponse, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}
	items, total, err := a.factory.AlertReceiver().List(ctx, page, pageSize)
	if err != nil {
		return nil, err
	}
	result := make([]*types.AlertReceiverView, 0, len(items))
	for _, item := range items {
		result = append(result, toAlertReceiverView(item))
	}
	return &types.ListAlertReceiverResponse{
		Items:    result,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (a *AlertReceiverController) Delete(ctx context.Context, id uint64) error {
	if id == 0 {
		return errors.New("receiver id is required")
	}
	return a.factory.AlertReceiver().Delete(ctx, id)
}

func (a *AlertReceiverController) Bind(ctx context.Context, virtualDatasourceID uint64, receiverID uint64) error {
	if virtualDatasourceID == 0 || receiverID == 0 {
		return errors.New("virtual datasource id and receiver id are required")
	}
	if _, err := a.factory.VirtualDatasource().Get(ctx, virtualDatasourceID); err != nil {
		return err
	}
	if _, err := a.factory.AlertReceiver().Get(ctx, receiverID); err != nil {
		return err
	}
	return a.factory.AlertReceiver().Bind(ctx, virtualDatasourceID, receiverID)
}

func (a *AlertReceiverController) Unbind(ctx context.Context, virtualDatasourceID uint64, receiverID uint64) error {
	if virtualDatasourceID == 0 || receiverID == 0 {
		return errors.New("virtual datasource id and receiver id are required")
	}
	return a.factory.AlertReceiver().Unbind(ctx, virtualDatasourceID, receiverID)
}

func toAlertReceiverView(receiver *model.AlertReceiver) *types.AlertReceiverView {
	mentionedList := decodeStringList(receiver.MentionedList)
	mentionedMobileList := decodeStringList(receiver.MentionedMobileList)
	return &types.AlertReceiverView{
		ID:                  receiver.ID,
		Name:                receiver.Name,
		Type:                receiver.Type,
		Enabled:             receiver.Enabled,
		WebhookURL:          receiver.WebhookURL,
		SecretConfigured:    strings.TrimSpace(receiver.Secret) != "",
		SendResolved:        receiver.SendResolved,
		TimeoutSeconds:      receiver.TimeoutSeconds,
		MessageType:         receiver.MessageType,
		MentionedList:       mentionedList,
		MentionedMobileList: mentionedMobileList,
		CreatedAt:           receiver.CreatedAt.Format(time.RFC3339),
		UpdatedAt:           receiver.UpdatedAt.Format(time.RFC3339),
	}
}

func cleanStringList(items []string) []string {
	result := make([]string, 0, len(items))
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		result = append(result, item)
	}
	return result
}

func decodeStringList(value string) []string {
	if strings.TrimSpace(value) == "" {
		return []string{}
	}
	var result []string
	if err := json.Unmarshal([]byte(value), &result); err != nil {
		return []string{}
	}
	return result
}
