package types

type (
	CreateDatasourceRequest struct {
		Name        string                   `json:"name" binding:"required"`
		Type        string                   `json:"type" binding:"required"`
		Description string                   `json:"description"`
		Enabled     *bool                    `json:"enabled"`
		Prometheus  *PrometheusConfigRequest `json:"prometheus"`
	}
	CreateVirtualDatasourceRequest struct {
		Name                    string                                 `json:"name" binding:"required"`
		Type                    string                                 `json:"type" binding:"required"`
		Category                string                                 `json:"category"`
		Description             string                                 `json:"description"`
		Enabled                 *bool                                  `json:"enabled"`
		RouteMode               string                                 `json:"route_mode"`
		Auth                    *VirtualDatasourceAuthRequest          `json:"auth"`
		RuleEnabled             *bool                                  `json:"rule_enabled"`
		RuleEvalIntervalSeconds int                                    `json:"rule_eval_interval_seconds"`
		Members                 []CreateVirtualDatasourceMemberRequest `json:"members" binding:"required"`
	}
	VirtualDatasourceAuthRequest struct {
		Enabled  *bool  `json:"enabled"`
		Type     string `json:"type"`
		Username string `json:"username"`
		Password string `json:"password"`
	}
	CreateVirtualDatasourceMemberRequest struct {
		DatasourceID uint64 `json:"datasource_id" binding:"required"`
		Weight       int    `json:"weight"`
		Priority     int    `json:"priority"`
		Enabled      *bool  `json:"enabled"`
	}
	GetVirtualDatasourceRequest struct {
		ID uint64 `uri:"id" binding:"required"`
	}
	ListVirtualDatasourceRequest struct {
		Page     int `form:"page" json:"page"`
		PageSize int `form:"page_size" json:"page_size"`
	}
	DeleteVirtualDatasourceRequest struct {
		ID uint64 `uri:"id" binding:"required"`
	}
	ListVirtualDatasourceResponse struct {
		Items    interface{} `json:"items"`
		Total    int64       `json:"total"`
		Page     int         `json:"page"`
		PageSize int         `json:"page_size"`
	}
	VirtualPrometheusQueryRequest struct {
		ID      uint64 `json:"id"`
		Query   string `json:"query"`
		Time    string `form:"time"`
		Timeout string `form:"timeout"`
	}
	VirtualPrometheusQueryURIRequest struct {
		ID uint64 `uri:"id" binding:"required"`
	}
	VirtualPrometheusQueryParamsRequest struct {
		Query   string `form:"query" binding:"required"`
		Time    string `form:"time"`
		Timeout string `form:"timeout"`
	}
	VirtualPrometheusQueryBodyRequest struct {
		Query   string `json:"query" form:"query" binding:"required"`
		Time    string `json:"time" form:"time"`
		Timeout string `json:"timeout" form:"timeout"`
	}
	VirtualPrometheusQueryRangeRequest struct {
		ID      uint64 `json:"id"`
		Query   string `json:"query"`
		Start   string `json:"start"`
		End     string `json:"end"`
		Step    string `json:"step"`
		Timeout string `json:"timeout"`
	}
	VirtualPrometheusQueryRangeParamsRequest struct {
		Query   string `form:"query" binding:"required"`
		Start   string `form:"start" binding:"required"`
		End     string `form:"end" binding:"required"`
		Step    string `form:"step" binding:"required"`
		Timeout string `form:"timeout"`
	}
	VirtualPrometheusQueryRangeBodyRequest struct {
		Query   string `json:"query" form:"query" binding:"required"`
		Start   string `json:"start" form:"start" binding:"required"`
		End     string `json:"end" form:"end" binding:"required"`
		Step    string `json:"step" form:"step" binding:"required"`
		Timeout string `json:"timeout" form:"timeout"`
	}
	VirtualPrometheusLabelsRequest struct {
		ID    uint64 `json:"id"`
		Start string `json:"start"`
		End   string `json:"end"`
	}
	VirtualPrometheusLabelsParamsRequest struct {
		Start string `form:"start"`
		End   string `form:"end"`
	}
	VirtualPrometheusLabelsBodyRequest struct {
		Start string `json:"start" form:"start"`
		End   string `json:"end" form:"end"`
	}
	VirtualPrometheusLabelValuesRequest struct {
		ID    uint64 `json:"id"`
		Label string `json:"label"`
		Start string `json:"start"`
		End   string `json:"end"`
	}
	VirtualPrometheusLabelValuesURIRequest struct {
		ID    uint64 `uri:"id" binding:"required"`
		Label string `uri:"label" binding:"required"`
	}
	VirtualPrometheusSeriesRequest struct {
		ID      uint64   `json:"id"`
		Matches []string `json:"matches"`
		Start   string   `json:"start"`
		End     string   `json:"end"`
	}
	VirtualPrometheusSeriesParamsRequest struct {
		Matches []string `form:"match[]"`
		Start   string   `form:"start"`
		End     string   `form:"end"`
	}
	VirtualPrometheusSeriesBodyRequest struct {
		Matches []string `json:"match[]" form:"match[]"`
		Start   string   `json:"start" form:"start"`
		End     string   `json:"end" form:"end"`
	}
	ListDatasourceRequest struct {
		Page     int `form:"page" json:"page"`
		PageSize int `form:"page_size" json:"page_size"`
	}
	GetDatasourceRequest struct {
		ID uint64 `uri:"id" binding:"required"`
	}
	DeleteDatasourceRequest struct {
		ID uint64 `uri:"id" binding:"required"`
	}
	ListDatasourceResponse struct {
		Items    interface{} `json:"items"`
		Total    int64       `json:"total"`
		Page     int         `json:"page"`
		PageSize int         `json:"page_size"`
	}
	PrometheusConfigRequest struct {
		BaseURL        string `json:"base_url" binding:"required"`
		AccessMode     string `json:"access_mode"`
		HTTPMethod     string `json:"http_method"`
		TimeoutSeconds int    `json:"timeout_seconds"`
		AuthType       string `json:"auth_type"`
		BasicUsername  string `json:"basic_username"`
		BasicPassword  string `json:"basic_password"`
		BearerToken    string `json:"bearer_token"`
		TLSEnabled     *bool  `json:"tls_enabled"`
		TLSSkipVerify  *bool  `json:"tls_skip_verify"`
		CACert         string `json:"ca_cert"`
		ClientCert     string `json:"client_cert"`
		ClientKey      string `json:"client_key"`
	}
	CreateAlertRuleRequest struct {
		Alert       string            `json:"alert" binding:"required"`
		Expr        string            `json:"expr" binding:"required"`
		ForSeconds  int               `json:"for_seconds"`
		Labels      map[string]string `json:"labels"`
		Annotations map[string]string `json:"annotations"`
		Enabled     *bool             `json:"enabled"`
	}
	GetAlertRuleRequest struct {
		ID uint64 `uri:"rule_id" binding:"required"`
	}
	AlertRuleURIRequest struct {
		VirtualDatasourceID uint64 `uri:"id" binding:"required"`
		RuleID              uint64 `uri:"rule_id" binding:"required"`
	}
	ListAlertRuleURIRequest struct {
		VirtualDatasourceID uint64 `uri:"id"`
	}
	ListAlertRuleRequest struct {
		VirtualDatasourceID uint64 `uri:"id" binding:"required"`
		Page                int    `form:"page" json:"page"`
		PageSize            int    `form:"page_size" json:"page_size"`
	}
	DeleteAlertRuleRequest struct {
		ID uint64 `uri:"rule_id" binding:"required"`
	}
	EvaluateAlertRuleRequest struct {
		ID uint64 `uri:"rule_id" binding:"required"`
	}
	ListAlertsRequest struct {
		VirtualDatasourceID uint64 `form:"virtual_datasource_id" json:"virtual_datasource_id"`
		State               string `form:"state" json:"state"`
		Page                int    `form:"page" json:"page"`
		PageSize            int    `form:"page_size" json:"page_size"`
	}
	AlertRuleView struct {
		ID                  uint64            `json:"id"`
		VirtualDatasourceID uint64            `json:"virtual_datasource_id"`
		Alert               string            `json:"alert"`
		Expr                string            `json:"expr"`
		ForSeconds          int               `json:"for_seconds"`
		Labels              map[string]string `json:"labels"`
		Annotations         map[string]string `json:"annotations"`
		Enabled             bool              `json:"enabled"`
		CreatedAt           string            `json:"created_at"`
		UpdatedAt           string            `json:"updated_at"`
	}
	ListAlertRuleResponse struct {
		Items    []*AlertRuleView `json:"items"`
		Total    int64            `json:"total"`
		Page     int              `json:"page"`
		PageSize int              `json:"page_size"`
	}
	AlertInstanceView struct {
		ID                  uint64            `json:"id"`
		RuleID              uint64            `json:"rule_id"`
		VirtualDatasourceID uint64            `json:"virtual_datasource_id"`
		Alert               string            `json:"alert"`
		Fingerprint         string            `json:"fingerprint"`
		Labels              map[string]string `json:"labels"`
		Annotations         map[string]string `json:"annotations"`
		State               string            `json:"state"`
		Value               string            `json:"value"`
		ActiveAt            string            `json:"active_at,omitempty"`
		FiringAt            string            `json:"firing_at,omitempty"`
		ResolvedAt          string            `json:"resolved_at,omitempty"`
		LastEvalAt          string            `json:"last_eval_at,omitempty"`
		LastError           string            `json:"last_error,omitempty"`
	}
	ListAlertsResponse struct {
		Items    []*AlertInstanceView `json:"items"`
		Total    int64                `json:"total"`
		Page     int                  `json:"page"`
		PageSize int                  `json:"page_size"`
	}
	CreateAlertReceiverRequest struct {
		Name                string   `json:"name" binding:"required"`
		Type                string   `json:"type" binding:"required"`
		Enabled             *bool    `json:"enabled"`
		WebhookURL          string   `json:"webhook_url"`
		Secret              string   `json:"secret"`
		SendResolved        *bool    `json:"send_resolved"`
		TimeoutSeconds      int      `json:"timeout_seconds"`
		MessageType         string   `json:"message_type"`
		MentionedList       []string `json:"mentioned_list"`
		MentionedMobileList []string `json:"mentioned_mobile_list"`
	}
	ListAlertReceiverRequest struct {
		Page     int `form:"page" json:"page"`
		PageSize int `form:"page_size" json:"page_size"`
	}
	GetAlertReceiverRequest struct {
		ID uint64 `uri:"receiver_id" binding:"required"`
	}
	DeleteAlertReceiverRequest struct {
		ID uint64 `uri:"receiver_id" binding:"required"`
	}
	BindAlertReceiverRequest struct {
		AlertReceiverID uint64 `json:"alert_receiver_id" binding:"required"`
	}
	VirtualDatasourceReceiverURIRequest struct {
		VirtualDatasourceID uint64 `uri:"id" binding:"required"`
		ReceiverID          uint64 `uri:"receiver_id" binding:"required"`
	}
	AlertReceiverView struct {
		ID                  uint64   `json:"id"`
		Name                string   `json:"name"`
		Type                string   `json:"type"`
		Enabled             bool     `json:"enabled"`
		WebhookURL          string   `json:"webhook_url"`
		SecretConfigured    bool     `json:"secret_configured"`
		SendResolved        bool     `json:"send_resolved"`
		TimeoutSeconds      int      `json:"timeout_seconds"`
		MessageType         string   `json:"message_type"`
		MentionedList       []string `json:"mentioned_list"`
		MentionedMobileList []string `json:"mentioned_mobile_list"`
		CreatedAt           string   `json:"created_at"`
		UpdatedAt           string   `json:"updated_at"`
	}
	ListAlertReceiverResponse struct {
		Items    []*AlertReceiverView `json:"items"`
		Total    int64                `json:"total"`
		Page     int                  `json:"page"`
		PageSize int                  `json:"page_size"`
	}
)
