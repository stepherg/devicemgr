// Package api provides HTTP API handlers and routing
package api

import (
	"context"
	"net/http"

	"github.com/stepherg/devicemgr/internal/api/handlers"
	"github.com/stepherg/devicemgr/internal/api/middleware"
	"github.com/stepherg/devicemgr/internal/backend/argus"
	"github.com/stepherg/devicemgr/internal/backend/talaria"
	"github.com/stepherg/devicemgr/internal/backend/tr1d1um"
	"github.com/stepherg/devicemgr/internal/backend/xconfadmin"
	"github.com/stepherg/devicemgr/internal/device"
	"github.com/stepherg/devicemgr/internal/observability"
)

// Router sets up HTTP routes and middleware
type Router struct {
	mux                *http.ServeMux
	metrics            *observability.Metrics
	health             *handlers.HealthHandler
	deviceHandler      *handlers.DeviceHandler
	command            *handlers.CommandHandler
	firmware           *handlers.FirmwareHandler
	webhook            *handlers.WebhookHandler
	telemetryHandler   *handlers.TelemetryHandler
	telemetryV2Handler *handlers.TelemetryV2Handler
	modelHandler       *handlers.ModelHandler
	environmentHandler *handlers.EnvironmentHandler
	dcmHandler         *handlers.DCMHandler
	rfcHandler         *handlers.RFCHandler
	listsHandler       *handlers.ListsHandler
}

// NewRouter creates a new HTTP router with middleware
func NewRouter(metrics *observability.Metrics, talariaClient *talaria.Client, tr1d1umClient *tr1d1um.Client, xconfClient *xconfadmin.Client, argusClient *argus.Client, deviceRegistry *device.Registry) *Router {
	logger := observability.Logger

	// Create in-memory command client (MVP - will use Redis in full HA version)
	commandClient := handlers.NewInMemoryCommandClient(logger)

	// Choose webhook client based on Argus availability
	var webhookClient handlers.WebhookClient
	if argusClient != nil {
		// Use Argus for persistent webhook storage
		webhookClient = argusClient
		logger.Info("using Argus for webhook storage")
	} else {
		// Fall back to in-memory storage (MVP - non-persistent)
		webhookClient = handlers.NewInMemoryWebhookClient(logger)
		logger.Warn("using in-memory webhook storage (non-persistent)")
	}

	// Create telemetry clients
	// V1 handler uses xconfClient wrapped in V1 adapter
	// V2 handler uses xconfClient directly (implements TelemetryV2Client interface)
	telemetryV1Client := handlers.NewXConfTelemetryClient(xconfClient)

	// Create model and environment clients
	modelClient := handlers.NewXConfModelClient(xconfClient)
	environmentClient := handlers.NewXConfEnvironmentClient(xconfClient)

	// Create firmware client
	firmwareClient := handlers.NewXConfFirmwareClient(xconfClient)

	// Create DCM clients
	dcmFormulaClient := handlers.NewXConfDCMFormulaClient(xconfClient)
	logUploadClient := handlers.NewXConfLogUploadSettingsClient(xconfClient)
	uploadRepoClient := handlers.NewXConfUploadRepositoryClient(xconfClient)
	deviceSettingsClient := handlers.NewXConfDeviceSettingsClient(xconfClient)

	// Create RFC clients
	rfcFeatureClient := xconfadmin.NewXConfRFCFeatureClient(xconfClient)
	rfcFeatureRuleClient := xconfadmin.NewXConfRFCFeatureRuleClient(xconfClient)

	// Lists clients (MAC/IP)
	macListClient := handlers.NewXConfMacListClient(xconfClient)
	ipGroupClient := handlers.NewXConfIPGroupClient(xconfClient)

	return &Router{
		mux:                http.NewServeMux(),
		metrics:            metrics,
		health:             handlers.NewHealthHandler(metrics, logger),
		deviceHandler:      handlers.NewDeviceHandler(talariaClient, tr1d1umClient, deviceRegistry, logger, metrics),
		command:            handlers.NewCommandHandler(commandClient, logger, metrics),
		firmware:           handlers.NewFirmwareHandler(firmwareClient, logger, metrics),
		webhook:            handlers.NewWebhookHandler(webhookClient, logger, metrics),
		telemetryHandler:   handlers.NewTelemetryHandler(telemetryV1Client, logger, metrics),
		telemetryV2Handler: handlers.NewTelemetryV2Handler(xconfClient, logger, metrics),
		modelHandler:       handlers.NewModelHandler(modelClient, logger, metrics),
		environmentHandler: handlers.NewEnvironmentHandler(environmentClient, logger, metrics),
		dcmHandler:         handlers.NewDCMHandler(dcmFormulaClient, logUploadClient, uploadRepoClient, deviceSettingsClient, logger, metrics),
		rfcHandler:         handlers.NewRFCHandler(rfcFeatureClient, rfcFeatureRuleClient, logger, metrics),
		listsHandler:       handlers.NewListsHandler(macListClient, ipGroupClient, metrics),
	}
}

// Handler returns the configured HTTP handler with all middleware
func (r *Router) Handler() http.Handler {
	var handler http.Handler = r.mux

	// Apply middleware in reverse order (last middleware wraps first)
	handler = middleware.Recovery(handler)
	handler = middleware.Logging(handler)
	handler = middleware.Metrics(handler, r.metrics)
	handler = middleware.CORS(handler)

	return handler
}

// RegisterRoutes registers all API routes
func (r *Router) RegisterRoutes() {
	// Health endpoints (no auth required)
	r.mux.HandleFunc("/api/v1/health", r.health.Health)
	r.mux.HandleFunc("/api/v1/ready", r.health.Ready)
	r.mux.HandleFunc("/api/v1/metrics", r.health.Metrics)

	// API endpoints (auth required - will be added by middleware)
	// Device endpoints
	r.mux.HandleFunc("GET /api/v1/devices", r.handleListDevices)
	r.mux.HandleFunc("GET /api/v1/devices/{deviceId}", r.handleGetDevice)
	r.mux.HandleFunc("GET /api/v1/devices/{deviceId}/status", r.handleGetDeviceStatus)

	// Command endpoints
	r.mux.HandleFunc("POST /api/v1/devices/{deviceId}/commands", r.handleExecuteCommand)
	r.mux.HandleFunc("GET /api/v1/devices/{deviceId}/commands", r.handleListCommands)
	r.mux.HandleFunc("GET /api/v1/commands/{commandID}", r.handleGetCommand)

	// Firmware endpoints
	r.mux.HandleFunc("GET /api/v1/firmware/configs", r.handleListFirmwareConfigs)
	r.mux.HandleFunc("POST /api/v1/firmware/configs", r.handleCreateFirmwareConfig)
	r.mux.HandleFunc("GET /api/v1/firmware/configs/{id}", r.handleGetFirmwareConfig)
	r.mux.HandleFunc("PUT /api/v1/firmware/configs", r.handleUpdateFirmwareConfig)
	r.mux.HandleFunc("DELETE /api/v1/firmware/configs/{id}", r.handleDeleteFirmwareConfig)
	r.mux.HandleFunc("GET /api/v1/firmware/configs/model/{id}", r.handleGetFirmwareConfigsByModel)
	r.mux.HandleFunc("POST /api/v1/firmware/configs/filtered", r.handleFilterFirmwareConfigs)
	r.mux.HandleFunc("POST /api/v1/firmware/configs/entities", r.handleBulkCreateFirmwareConfigs)
	r.mux.HandleFunc("PUT /api/v1/firmware/configs/entities", r.handleBulkUpdateFirmwareConfigs)

	// Firmware Rules endpoints
	r.mux.HandleFunc("GET /api/v1/firmware/rules", r.handleListFirmwareRules)
	r.mux.HandleFunc("POST /api/v1/firmware/rules", r.handleCreateFirmwareRule)
	r.mux.HandleFunc("GET /api/v1/firmware/rules/{id}", r.handleGetFirmwareRule)
	r.mux.HandleFunc("PUT /api/v1/firmware/rules", r.handleUpdateFirmwareRule)
	r.mux.HandleFunc("DELETE /api/v1/firmware/rules/{id}", r.handleDeleteFirmwareRule)
	r.mux.HandleFunc("POST /api/v1/firmware/rules/filtered", r.handleFilterFirmwareRules)
	r.mux.HandleFunc("POST /api/v1/firmware/rules/entities", r.handleBulkCreateFirmwareRules)
	r.mux.HandleFunc("PUT /api/v1/firmware/rules/entities", r.handleBulkUpdateFirmwareRules)

	// Firmware Rule Templates endpoints
	r.mux.HandleFunc("GET /api/v1/firmware/rule-templates", r.handleListFirmwareRuleTemplates)
	r.mux.HandleFunc("POST /api/v1/firmware/rule-templates", r.handleCreateFirmwareRuleTemplate)
	r.mux.HandleFunc("GET /api/v1/firmware/rule-templates/{id}", r.handleGetFirmwareRuleTemplate)
	r.mux.HandleFunc("PUT /api/v1/firmware/rule-templates", r.handleUpdateFirmwareRuleTemplate)
	r.mux.HandleFunc("DELETE /api/v1/firmware/rule-templates/{id}", r.handleDeleteFirmwareRuleTemplate)
	r.mux.HandleFunc("GET /api/v1/firmware/rule-templates/{id}/export", r.handleExportFirmwareRuleTemplate)

	// DCM Formula endpoints
	r.mux.HandleFunc("GET /api/v1/dcm/formulas", r.handleListDCMFormulas)
	r.mux.HandleFunc("POST /api/v1/dcm/formulas", r.handleCreateDCMFormula)
	r.mux.HandleFunc("GET /api/v1/dcm/formulas/{id}", r.handleGetDCMFormula)
	r.mux.HandleFunc("PUT /api/v1/dcm/formulas/{id}", r.handleUpdateDCMFormula)
	r.mux.HandleFunc("DELETE /api/v1/dcm/formulas/{id}", r.handleDeleteDCMFormula)
	r.mux.HandleFunc("POST /api/v1/dcm/formulas/filter", r.handleFilterDCMFormulas)
	r.mux.HandleFunc("POST /api/v1/dcm/formulas/bulk", r.handleBulkCreateDCMFormulas)
	r.mux.HandleFunc("PUT /api/v1/dcm/formulas/bulk", r.handleBulkUpdateDCMFormulas)

	// DCM Log Upload Settings endpoints
	r.mux.HandleFunc("GET /api/v1/dcm/logupload", r.handleListLogUploadSettings)
	r.mux.HandleFunc("POST /api/v1/dcm/logupload", r.handleCreateLogUploadSettings)
	r.mux.HandleFunc("GET /api/v1/dcm/logupload/{id}", r.handleGetLogUploadSettings)
	r.mux.HandleFunc("PUT /api/v1/dcm/logupload/{id}", r.handleUpdateLogUploadSettings)
	r.mux.HandleFunc("DELETE /api/v1/dcm/logupload/{id}", r.handleDeleteLogUploadSettings)
	r.mux.HandleFunc("POST /api/v1/dcm/logupload/filter", r.handleFilterLogUploadSettings)

	// DCM Upload Repository endpoints
	r.mux.HandleFunc("GET /api/v1/dcm/uploadrepositories", r.handleListUploadRepositories)
	r.mux.HandleFunc("POST /api/v1/dcm/uploadrepositories", r.handleCreateUploadRepository)
	r.mux.HandleFunc("GET /api/v1/dcm/uploadrepositories/{id}", r.handleGetUploadRepository)
	r.mux.HandleFunc("PUT /api/v1/dcm/uploadrepositories/{id}", r.handleUpdateUploadRepository)
	r.mux.HandleFunc("DELETE /api/v1/dcm/uploadrepositories/{id}", r.handleDeleteUploadRepository)
	r.mux.HandleFunc("POST /api/v1/dcm/uploadrepositories/filter", r.handleFilterUploadRepositories)

	// DCM Device Settings endpoints
	r.mux.HandleFunc("GET /api/v1/dcm/devicesettings", r.handleListDeviceSettings)
	r.mux.HandleFunc("POST /api/v1/dcm/devicesettings", r.handleCreateDeviceSettings)
	r.mux.HandleFunc("GET /api/v1/dcm/devicesettings/{id}", r.handleGetDeviceSettings)
	r.mux.HandleFunc("PUT /api/v1/dcm/devicesettings/{id}", r.handleUpdateDeviceSettings)
	r.mux.HandleFunc("DELETE /api/v1/dcm/devicesettings/{id}", r.handleDeleteDeviceSettings)
	r.mux.HandleFunc("POST /api/v1/dcm/devicesettings/filter", r.handleFilterDeviceSettings)

	// RFC Feature endpoints
	r.mux.HandleFunc("GET /api/v1/rfc/features", r.handleListRFCFeatures)
	r.mux.HandleFunc("POST /api/v1/rfc/features", r.handleCreateRFCFeature)
	r.mux.HandleFunc("GET /api/v1/rfc/features/{id}", r.handleGetRFCFeature)
	r.mux.HandleFunc("PUT /api/v1/rfc/features/{id}", r.handleUpdateRFCFeature)
	r.mux.HandleFunc("DELETE /api/v1/rfc/features/{id}", r.handleDeleteRFCFeature)
	r.mux.HandleFunc("POST /api/v1/rfc/features/filter", r.handleFilterRFCFeatures)
	r.mux.HandleFunc("POST /api/v1/rfc/features/bulk", r.handleBulkCreateRFCFeatures)
	r.mux.HandleFunc("PUT /api/v1/rfc/features/bulk", r.handleBulkUpdateRFCFeatures)
	r.mux.HandleFunc("POST /api/v1/rfc/features/test", r.handleTestRFCFeature)
	r.mux.HandleFunc("GET /api/v1/rfc/features/export", r.handleExportRFCFeatures)
	r.mux.HandleFunc("POST /api/v1/rfc/features/import", r.handleImportRFCFeatures)

	// RFC Feature Rule endpoints
	r.mux.HandleFunc("GET /api/v1/rfc/rules", r.handleListRFCFeatureRules)
	r.mux.HandleFunc("POST /api/v1/rfc/rules", r.handleCreateRFCFeatureRule)
	r.mux.HandleFunc("GET /api/v1/rfc/rules/{id}", r.handleGetRFCFeatureRule)
	r.mux.HandleFunc("PUT /api/v1/rfc/rules/{id}", r.handleUpdateRFCFeatureRule)
	r.mux.HandleFunc("DELETE /api/v1/rfc/rules/{id}", r.handleDeleteRFCFeatureRule)
	r.mux.HandleFunc("POST /api/v1/rfc/rules/filter", r.handleFilterRFCFeatureRules)
	r.mux.HandleFunc("POST /api/v1/rfc/rules/bulk", r.handleBulkCreateRFCFeatureRules)
	r.mux.HandleFunc("PUT /api/v1/rfc/rules/bulk", r.handleBulkUpdateRFCFeatureRules)
	r.mux.HandleFunc("POST /api/v1/rfc/rules/test", r.handleTestRFCFeatureRule)
	r.mux.HandleFunc("GET /api/v1/rfc/rules/export", r.handleExportRFCFeatureRules)
	r.mux.HandleFunc("POST /api/v1/rfc/rules/import", r.handleImportRFCFeatureRules)

	// Webhook endpoints
	r.mux.HandleFunc("GET /api/v1/webhooks", r.handleListWebhooks)
	r.mux.HandleFunc("POST /api/v1/webhooks", r.handleCreateWebhook)
	r.mux.HandleFunc("GET /api/v1/webhooks/{webhookId}", r.handleGetWebhook)
	r.mux.HandleFunc("PUT /api/v1/webhooks/{webhookId}", r.handleUpdateWebhook)
	r.mux.HandleFunc("DELETE /api/v1/webhooks/{webhookId}", r.handleDeleteWebhook)

	// Telemetry endpoints
	// V1 Rules
	r.mux.HandleFunc("GET /api/v1/telemetry/rules", r.handleListRules)
	r.mux.HandleFunc("POST /api/v1/telemetry/rules", r.handleCreateRule)
	r.mux.HandleFunc("GET /api/v1/telemetry/rules/{ruleId}", r.handleGetRule)
	r.mux.HandleFunc("PUT /api/v1/telemetry/rules/{ruleId}", r.handleUpdateRule)
	r.mux.HandleFunc("DELETE /api/v1/telemetry/rules/{ruleId}", r.handleDeleteRule)
	// V1 Profiles
	r.mux.HandleFunc("GET /api/v1/telemetry/profiles", r.handleListProfiles)
	r.mux.HandleFunc("POST /api/v1/telemetry/profiles", r.handleCreateProfile)
	r.mux.HandleFunc("GET /api/v1/telemetry/profiles/{profileId}", r.handleGetProfile)
	r.mux.HandleFunc("PUT /api/v1/telemetry/profiles/{profileId}", r.handleUpdateProfile)
	r.mux.HandleFunc("DELETE /api/v1/telemetry/profiles/{profileId}", r.handleDeleteProfile)

	// Telemetry V2 endpoints
	// V2 Rules
	r.mux.HandleFunc("GET /api/v2/telemetry/rules", r.handleListRulesV2)
	r.mux.HandleFunc("POST /api/v2/telemetry/rules", r.handleCreateRuleV2)
	r.mux.HandleFunc("GET /api/v2/telemetry/rules/{ruleId}", r.handleGetRuleV2)
	r.mux.HandleFunc("PUT /api/v2/telemetry/rules/{ruleId}", r.handleUpdateRuleV2)
	r.mux.HandleFunc("DELETE /api/v2/telemetry/rules/{ruleId}", r.handleDeleteRuleV2)
	// V2 Profiles
	r.mux.HandleFunc("GET /api/v2/telemetry/profiles", r.handleListProfilesV2)
	r.mux.HandleFunc("POST /api/v2/telemetry/profiles", r.handleCreateProfileV2)
	r.mux.HandleFunc("GET /api/v2/telemetry/profiles/{profileId}", r.handleGetProfileV2)
	r.mux.HandleFunc("PUT /api/v2/telemetry/profiles/{profileId}", r.handleUpdateProfileV2)
	r.mux.HandleFunc("DELETE /api/v2/telemetry/profiles/{profileId}", r.handleDeleteProfileV2)

	// Model endpoints
	r.mux.HandleFunc("GET /api/v1/models", r.handleListModels)
	r.mux.HandleFunc("POST /api/v1/models", r.handleCreateModel)
	r.mux.HandleFunc("GET /api/v1/models/{id}", r.handleGetModel)
	r.mux.HandleFunc("PUT /api/v1/models", r.handleUpdateModel)
	r.mux.HandleFunc("DELETE /api/v1/models/{id}", r.handleDeleteModel)

	// Environment endpoints
	r.mux.HandleFunc("GET /api/v1/environments", r.handleListEnvironments)
	r.mux.HandleFunc("POST /api/v1/environments", r.handleCreateEnvironment)
	r.mux.HandleFunc("GET /api/v1/environments/{id}", r.handleGetEnvironment)
	r.mux.HandleFunc("PUT /api/v1/environments", r.handleUpdateEnvironment)
	r.mux.HandleFunc("DELETE /api/v1/environments/{id}", r.handleDeleteEnvironment)

	// Lists endpoints (MAC lists and IP address groups)
	// MAC lists
	r.mux.HandleFunc("GET /api/v1/lists/mac", r.handleListMacLists)
	r.mux.HandleFunc("POST /api/v1/lists/mac", r.handleCreateMacList)
	r.mux.HandleFunc("GET /api/v1/lists/mac/{id}", r.handleGetMacList)
	r.mux.HandleFunc("PUT /api/v1/lists/mac", r.handleUpdateMacList)
	r.mux.HandleFunc("DELETE /api/v1/lists/mac/{id}", r.handleDeleteMacList)
	r.mux.HandleFunc("POST /api/v1/lists/mac/{id}/add", r.handleAddMacEntries)
	r.mux.HandleFunc("POST /api/v1/lists/mac/{id}/remove", r.handleRemoveMacEntries)

	// IP address groups
	r.mux.HandleFunc("GET /api/v1/lists/ip", r.handleListIPGroups)
	r.mux.HandleFunc("POST /api/v1/lists/ip", r.handleCreateIPGroup)
	r.mux.HandleFunc("GET /api/v1/lists/ip/{id}", r.handleGetIPGroup)
	r.mux.HandleFunc("PUT /api/v1/lists/ip", r.handleUpdateIPGroup)
	r.mux.HandleFunc("DELETE /api/v1/lists/ip/{id}", r.handleDeleteIPGroup)
	r.mux.HandleFunc("POST /api/v1/lists/ip/{id}/add", r.handleAddIPEntries)
	r.mux.HandleFunc("POST /api/v1/lists/ip/{id}/remove", r.handleRemoveIPEntries)
}

// Device route handlers

// handleListDevices routes GET /api/v1/devices to the device handler
func (r *Router) handleListDevices(w http.ResponseWriter, req *http.Request) {
	r.deviceHandler.ListDevices(w, req)
}

// handleGetDevice routes GET /api/v1/devices/{deviceId} to the device handler
func (r *Router) handleGetDevice(w http.ResponseWriter, req *http.Request) {
	deviceID := req.PathValue("deviceId")
	if deviceID == "" {
		http.Error(w, "Device ID is required", http.StatusBadRequest)
		return
	}

	// Set deviceID in context for handler
	ctx := context.WithValue(req.Context(), "deviceID", deviceID)
	r.deviceHandler.GetDevice(w, req.WithContext(ctx))
}

// handleGetDeviceStatus routes GET /api/v1/devices/{deviceId}/status to the device handler
func (r *Router) handleGetDeviceStatus(w http.ResponseWriter, req *http.Request) {
	deviceID := req.PathValue("deviceId")
	if deviceID == "" {
		http.Error(w, "Device ID is required", http.StatusBadRequest)
		return
	}

	// Set deviceID in context for handler
	ctx := context.WithValue(req.Context(), "deviceID", deviceID)
	r.deviceHandler.GetDeviceStatus(w, req.WithContext(ctx))
}

// Command route handlers

// handleExecuteCommand routes POST /api/v1/devices/{deviceId}/commands to the command handler
func (r *Router) handleExecuteCommand(w http.ResponseWriter, req *http.Request) {
	r.command.ExecuteCommand(w, req)
}

// handleListCommands routes GET /api/v1/devices/{deviceId}/commands to the command handler
func (r *Router) handleListCommands(w http.ResponseWriter, req *http.Request) {
	r.command.ListCommands(w, req)
}

// handleGetCommand routes GET /api/v1/commands/{commandID} to the command handler
func (r *Router) handleGetCommand(w http.ResponseWriter, req *http.Request) {
	r.command.GetCommand(w, req)
}

// Firmware route handlers

// Firmware Config handlers
func (r *Router) handleListFirmwareConfigs(w http.ResponseWriter, req *http.Request) {
	r.firmware.ListFirmwareConfigs(w, req)
}

func (r *Router) handleCreateFirmwareConfig(w http.ResponseWriter, req *http.Request) {
	r.firmware.CreateFirmwareConfig(w, req)
}

func (r *Router) handleGetFirmwareConfig(w http.ResponseWriter, req *http.Request) {
	r.firmware.GetFirmwareConfig(w, req)
}

func (r *Router) handleUpdateFirmwareConfig(w http.ResponseWriter, req *http.Request) {
	r.firmware.UpdateFirmwareConfig(w, req)
}

func (r *Router) handleDeleteFirmwareConfig(w http.ResponseWriter, req *http.Request) {
	r.firmware.DeleteFirmwareConfig(w, req)
}

func (r *Router) handleGetFirmwareConfigsByModel(w http.ResponseWriter, req *http.Request) {
	r.firmware.GetFirmwareConfigsByModel(w, req)
}

func (r *Router) handleFilterFirmwareConfigs(w http.ResponseWriter, req *http.Request) {
	r.firmware.FilterFirmwareConfigs(w, req)
}

func (r *Router) handleBulkCreateFirmwareConfigs(w http.ResponseWriter, req *http.Request) {
	r.firmware.BulkCreateFirmwareConfigs(w, req)
}

func (r *Router) handleBulkUpdateFirmwareConfigs(w http.ResponseWriter, req *http.Request) {
	r.firmware.BulkUpdateFirmwareConfigs(w, req)
}

// Firmware Rule handlers
func (r *Router) handleListFirmwareRules(w http.ResponseWriter, req *http.Request) {
	r.firmware.ListFirmwareRules(w, req)
}

func (r *Router) handleCreateFirmwareRule(w http.ResponseWriter, req *http.Request) {
	r.firmware.CreateFirmwareRule(w, req)
}

func (r *Router) handleGetFirmwareRule(w http.ResponseWriter, req *http.Request) {
	r.firmware.GetFirmwareRule(w, req)
}

func (r *Router) handleUpdateFirmwareRule(w http.ResponseWriter, req *http.Request) {
	r.firmware.UpdateFirmwareRule(w, req)
}

func (r *Router) handleDeleteFirmwareRule(w http.ResponseWriter, req *http.Request) {
	r.firmware.DeleteFirmwareRule(w, req)
}

func (r *Router) handleFilterFirmwareRules(w http.ResponseWriter, req *http.Request) {
	r.firmware.FilterFirmwareRules(w, req)
}

func (r *Router) handleBulkCreateFirmwareRules(w http.ResponseWriter, req *http.Request) {
	r.firmware.BulkCreateFirmwareRules(w, req)
}

func (r *Router) handleBulkUpdateFirmwareRules(w http.ResponseWriter, req *http.Request) {
	r.firmware.BulkUpdateFirmwareRules(w, req)
}

// Firmware Rule Template handlers
func (r *Router) handleListFirmwareRuleTemplates(w http.ResponseWriter, req *http.Request) {
	r.firmware.ListFirmwareRuleTemplates(w, req)
}

func (r *Router) handleCreateFirmwareRuleTemplate(w http.ResponseWriter, req *http.Request) {
	r.firmware.CreateFirmwareRuleTemplate(w, req)
}

func (r *Router) handleGetFirmwareRuleTemplate(w http.ResponseWriter, req *http.Request) {
	r.firmware.GetFirmwareRuleTemplate(w, req)
}

func (r *Router) handleUpdateFirmwareRuleTemplate(w http.ResponseWriter, req *http.Request) {
	r.firmware.UpdateFirmwareRuleTemplate(w, req)
}

func (r *Router) handleDeleteFirmwareRuleTemplate(w http.ResponseWriter, req *http.Request) {
	r.firmware.DeleteFirmwareRuleTemplate(w, req)
}

func (r *Router) handleExportFirmwareRuleTemplate(w http.ResponseWriter, req *http.Request) {
	r.firmware.ExportFirmwareRuleTemplate(w, req)
}

func (r *Router) handleExportAllFirmwareRuleTemplates(w http.ResponseWriter, req *http.Request) {
	r.firmware.ExportAllFirmwareRuleTemplates(w, req)
}

func (r *Router) handleImportFirmwareRuleTemplate(w http.ResponseWriter, req *http.Request) {
	r.firmware.ImportFirmwareRuleTemplate(w, req)
}

// DCM route handlers

// DCM Formula handlers
func (r *Router) handleListDCMFormulas(w http.ResponseWriter, req *http.Request) {
	r.dcmHandler.ListDCMFormulas(w, req)
}

func (r *Router) handleCreateDCMFormula(w http.ResponseWriter, req *http.Request) {
	r.dcmHandler.CreateDCMFormula(w, req)
}

func (r *Router) handleGetDCMFormula(w http.ResponseWriter, req *http.Request) {
	r.dcmHandler.GetDCMFormula(w, req)
}

func (r *Router) handleUpdateDCMFormula(w http.ResponseWriter, req *http.Request) {
	r.dcmHandler.UpdateDCMFormula(w, req)
}

func (r *Router) handleDeleteDCMFormula(w http.ResponseWriter, req *http.Request) {
	r.dcmHandler.DeleteDCMFormula(w, req)
}

func (r *Router) handleFilterDCMFormulas(w http.ResponseWriter, req *http.Request) {
	r.dcmHandler.FilterDCMFormulas(w, req)
}

func (r *Router) handleBulkCreateDCMFormulas(w http.ResponseWriter, req *http.Request) {
	r.dcmHandler.BulkCreateDCMFormulas(w, req)
}

func (r *Router) handleBulkUpdateDCMFormulas(w http.ResponseWriter, req *http.Request) {
	r.dcmHandler.BulkUpdateDCMFormulas(w, req)
}

// Log Upload Settings handlers
func (r *Router) handleListLogUploadSettings(w http.ResponseWriter, req *http.Request) {
	r.dcmHandler.ListLogUploadSettings(w, req)
}

func (r *Router) handleCreateLogUploadSettings(w http.ResponseWriter, req *http.Request) {
	r.dcmHandler.CreateLogUploadSettings(w, req)
}

func (r *Router) handleGetLogUploadSettings(w http.ResponseWriter, req *http.Request) {
	r.dcmHandler.GetLogUploadSettings(w, req)
}

func (r *Router) handleUpdateLogUploadSettings(w http.ResponseWriter, req *http.Request) {
	r.dcmHandler.UpdateLogUploadSettings(w, req)
}

func (r *Router) handleDeleteLogUploadSettings(w http.ResponseWriter, req *http.Request) {
	r.dcmHandler.DeleteLogUploadSettings(w, req)
}

func (r *Router) handleFilterLogUploadSettings(w http.ResponseWriter, req *http.Request) {
	r.dcmHandler.FilterLogUploadSettings(w, req)
}

// Upload Repository handlers
func (r *Router) handleListUploadRepositories(w http.ResponseWriter, req *http.Request) {
	r.dcmHandler.ListUploadRepositories(w, req)
}

func (r *Router) handleCreateUploadRepository(w http.ResponseWriter, req *http.Request) {
	r.dcmHandler.CreateUploadRepository(w, req)
}

func (r *Router) handleGetUploadRepository(w http.ResponseWriter, req *http.Request) {
	r.dcmHandler.GetUploadRepository(w, req)
}

func (r *Router) handleUpdateUploadRepository(w http.ResponseWriter, req *http.Request) {
	r.dcmHandler.UpdateUploadRepository(w, req)
}

func (r *Router) handleDeleteUploadRepository(w http.ResponseWriter, req *http.Request) {
	r.dcmHandler.DeleteUploadRepository(w, req)
}

func (r *Router) handleFilterUploadRepositories(w http.ResponseWriter, req *http.Request) {
	r.dcmHandler.FilterUploadRepositories(w, req)
}

// Device Settings handlers
func (r *Router) handleListDeviceSettings(w http.ResponseWriter, req *http.Request) {
	r.dcmHandler.ListDeviceSettings(w, req)
}

func (r *Router) handleCreateDeviceSettings(w http.ResponseWriter, req *http.Request) {
	r.dcmHandler.CreateDeviceSettings(w, req)
}

func (r *Router) handleGetDeviceSettings(w http.ResponseWriter, req *http.Request) {
	r.dcmHandler.GetDeviceSettings(w, req)
}

func (r *Router) handleUpdateDeviceSettings(w http.ResponseWriter, req *http.Request) {
	r.dcmHandler.UpdateDeviceSettings(w, req)
}

func (r *Router) handleDeleteDeviceSettings(w http.ResponseWriter, req *http.Request) {
	r.dcmHandler.DeleteDeviceSettings(w, req)
}

func (r *Router) handleFilterDeviceSettings(w http.ResponseWriter, req *http.Request) {
	r.dcmHandler.FilterDeviceSettings(w, req)
}

// Webhook route handlers

// handleListWebhooks routes GET /api/v1/webhooks to the webhook handler
func (r *Router) handleListWebhooks(w http.ResponseWriter, req *http.Request) {
	r.webhook.ListWebhooks(w, req)
}

// handleCreateWebhook routes POST /api/v1/webhooks to the webhook handler
func (r *Router) handleCreateWebhook(w http.ResponseWriter, req *http.Request) {
	r.webhook.CreateWebhook(w, req)
}

// handleGetWebhook routes GET /api/v1/webhooks/{webhookId} to the webhook handler
func (r *Router) handleGetWebhook(w http.ResponseWriter, req *http.Request) {
	r.webhook.GetWebhook(w, req)
}

// handleUpdateWebhook routes PUT /api/v1/webhooks/{webhookId} to the webhook handler
func (r *Router) handleUpdateWebhook(w http.ResponseWriter, req *http.Request) {
	r.webhook.UpdateWebhook(w, req)
}

// handleDeleteWebhook routes DELETE /api/v1/webhooks/{webhookId} to the webhook handler
func (r *Router) handleDeleteWebhook(w http.ResponseWriter, req *http.Request) {
	r.webhook.DeleteWebhook(w, req)
}

// Telemetry Rule route handlers

// handleListRules routes GET /api/v1/telemetry/rules to the telemetry handler
func (r *Router) handleListRules(w http.ResponseWriter, req *http.Request) {
	r.telemetryHandler.ListRules(w, req)
}

// handleCreateRule routes POST /api/v1/telemetry/rules to the telemetry handler
func (r *Router) handleCreateRule(w http.ResponseWriter, req *http.Request) {
	r.telemetryHandler.CreateRule(w, req)
}

// handleGetRule routes GET /api/v1/telemetry/rules/{ruleId} to the telemetry handler
func (r *Router) handleGetRule(w http.ResponseWriter, req *http.Request) {
	r.telemetryHandler.GetRule(w, req)
}

// handleUpdateRule routes PUT /api/v1/telemetry/rules/{ruleId} to the telemetry handler
func (r *Router) handleUpdateRule(w http.ResponseWriter, req *http.Request) {
	r.telemetryHandler.UpdateRule(w, req)
}

// handleDeleteRule routes DELETE /api/v1/telemetry/rules/{ruleId} to the telemetry handler
func (r *Router) handleDeleteRule(w http.ResponseWriter, req *http.Request) {
	r.telemetryHandler.DeleteRule(w, req)
}

// Telemetry Profile route handlers

// handleListProfiles routes GET /api/v1/telemetry/profiles to the telemetry handler
func (r *Router) handleListProfiles(w http.ResponseWriter, req *http.Request) {
	r.telemetryHandler.ListProfiles(w, req)
}

// handleCreateProfile routes POST /api/v1/telemetry/profiles to the telemetry handler
func (r *Router) handleCreateProfile(w http.ResponseWriter, req *http.Request) {
	r.telemetryHandler.CreateProfile(w, req)
}

// handleGetProfile routes GET /api/v1/telemetry/profiles/{profileId} to the telemetry handler
func (r *Router) handleGetProfile(w http.ResponseWriter, req *http.Request) {
	r.telemetryHandler.GetProfile(w, req)
}

// handleUpdateProfile routes PUT /api/v1/telemetry/profiles/{profileId} to the telemetry handler
func (r *Router) handleUpdateProfile(w http.ResponseWriter, req *http.Request) {
	r.telemetryHandler.UpdateProfile(w, req)
}

// handleDeleteProfile routes DELETE /api/v1/telemetry/profiles/{profileId} to the telemetry handler
func (r *Router) handleDeleteProfile(w http.ResponseWriter, req *http.Request) {
	r.telemetryHandler.DeleteProfile(w, req)
}

// Telemetry V2 Rule route handlers

// handleListRulesV2 routes GET /api/v2/telemetry/rules to the telemetry v2 handler
func (r *Router) handleListRulesV2(w http.ResponseWriter, req *http.Request) {
	r.telemetryV2Handler.ListRules(w, req)
}

// handleCreateRuleV2 routes POST /api/v2/telemetry/rules to the telemetry v2 handler
func (r *Router) handleCreateRuleV2(w http.ResponseWriter, req *http.Request) {
	r.telemetryV2Handler.CreateRule(w, req)
}

// handleGetRuleV2 routes GET /api/v2/telemetry/rules/{ruleId} to the telemetry v2 handler
func (r *Router) handleGetRuleV2(w http.ResponseWriter, req *http.Request) {
	r.telemetryV2Handler.GetRule(w, req)
}

// handleUpdateRuleV2 routes PUT /api/v2/telemetry/rules/{ruleId} to the telemetry v2 handler
func (r *Router) handleUpdateRuleV2(w http.ResponseWriter, req *http.Request) {
	r.telemetryV2Handler.UpdateRule(w, req)
}

// handleDeleteRuleV2 routes DELETE /api/v2/telemetry/rules/{ruleId} to the telemetry v2 handler
func (r *Router) handleDeleteRuleV2(w http.ResponseWriter, req *http.Request) {
	r.telemetryV2Handler.DeleteRule(w, req)
}

// Telemetry V2 Profile route handlers

// handleListProfilesV2 routes GET /api/v2/telemetry/profiles to the telemetry v2 handler
func (r *Router) handleListProfilesV2(w http.ResponseWriter, req *http.Request) {
	r.telemetryV2Handler.ListProfiles(w, req)
}

// handleCreateProfileV2 routes POST /api/v2/telemetry/profiles to the telemetry v2 handler
func (r *Router) handleCreateProfileV2(w http.ResponseWriter, req *http.Request) {
	r.telemetryV2Handler.CreateProfile(w, req)
}

// handleGetProfileV2 routes GET /api/v2/telemetry/profiles/{profileId} to the telemetry v2 handler
func (r *Router) handleGetProfileV2(w http.ResponseWriter, req *http.Request) {
	r.telemetryV2Handler.GetProfile(w, req)
}

// handleUpdateProfileV2 routes PUT /api/v2/telemetry/profiles/{profileId} to the telemetry v2 handler
func (r *Router) handleUpdateProfileV2(w http.ResponseWriter, req *http.Request) {
	r.telemetryV2Handler.UpdateProfile(w, req)
}

// handleDeleteProfileV2 routes DELETE /api/v2/telemetry/profiles/{profileId} to the telemetry v2 handler
func (r *Router) handleDeleteProfileV2(w http.ResponseWriter, req *http.Request) {
	r.telemetryV2Handler.DeleteProfile(w, req)
}

// Model route handlers

// handleListModels routes GET /api/v1/models to the model handler
func (r *Router) handleListModels(w http.ResponseWriter, req *http.Request) {
	r.modelHandler.ListModels(w, req)
}

// handleCreateModel routes POST /api/v1/models to the model handler
func (r *Router) handleCreateModel(w http.ResponseWriter, req *http.Request) {
	r.modelHandler.CreateModel(w, req)
}

// handleGetModel routes GET /api/v1/models/{id} to the model handler
func (r *Router) handleGetModel(w http.ResponseWriter, req *http.Request) {
	r.modelHandler.GetModel(w, req)
}

// handleUpdateModel routes PUT /api/v1/models to the model handler
func (r *Router) handleUpdateModel(w http.ResponseWriter, req *http.Request) {
	r.modelHandler.UpdateModel(w, req)
}

// handleDeleteModel routes DELETE /api/v1/models/{id} to the model handler
func (r *Router) handleDeleteModel(w http.ResponseWriter, req *http.Request) {
	r.modelHandler.DeleteModel(w, req)
}

// Environment route handlers

// handleListEnvironments routes GET /api/v1/environments to the environment handler
func (r *Router) handleListEnvironments(w http.ResponseWriter, req *http.Request) {
	r.environmentHandler.ListEnvironments(w, req)
}

// handleCreateEnvironment routes POST /api/v1/environments to the environment handler
func (r *Router) handleCreateEnvironment(w http.ResponseWriter, req *http.Request) {
	r.environmentHandler.CreateEnvironment(w, req)
}

// handleGetEnvironment routes GET /api/v1/environments/{id} to the environment handler
func (r *Router) handleGetEnvironment(w http.ResponseWriter, req *http.Request) {
	r.environmentHandler.GetEnvironment(w, req)
}

// handleUpdateEnvironment routes PUT /api/v1/environments to the environment handler
func (r *Router) handleUpdateEnvironment(w http.ResponseWriter, req *http.Request) {
	r.environmentHandler.UpdateEnvironment(w, req)
}

// handleDeleteEnvironment routes DELETE /api/v1/environments/{id} to the environment handler
func (r *Router) handleDeleteEnvironment(w http.ResponseWriter, req *http.Request) {
	r.environmentHandler.DeleteEnvironment(w, req)
}

// Lists route handlers
// MAC lists
func (r *Router) handleListMacLists(w http.ResponseWriter, req *http.Request) {
	r.listsHandler.ListMac(w, req)
}
func (r *Router) handleCreateMacList(w http.ResponseWriter, req *http.Request) {
	r.listsHandler.CreateMac(w, req)
}
func (r *Router) handleGetMacList(w http.ResponseWriter, req *http.Request) {
	r.listsHandler.GetMac(w, req)
}
func (r *Router) handleUpdateMacList(w http.ResponseWriter, req *http.Request) {
	r.listsHandler.UpdateMac(w, req)
}
func (r *Router) handleDeleteMacList(w http.ResponseWriter, req *http.Request) {
	r.listsHandler.DeleteMac(w, req)
}
func (r *Router) handleAddMacEntries(w http.ResponseWriter, req *http.Request) {
	r.listsHandler.AddMacEntries(w, req)
}
func (r *Router) handleRemoveMacEntries(w http.ResponseWriter, req *http.Request) {
	r.listsHandler.RemoveMacEntries(w, req)
}

// IP groups
func (r *Router) handleListIPGroups(w http.ResponseWriter, req *http.Request) {
	r.listsHandler.ListIP(w, req)
}
func (r *Router) handleCreateIPGroup(w http.ResponseWriter, req *http.Request) {
	r.listsHandler.CreateIP(w, req)
}
func (r *Router) handleGetIPGroup(w http.ResponseWriter, req *http.Request) {
	r.listsHandler.GetIP(w, req)
}
func (r *Router) handleUpdateIPGroup(w http.ResponseWriter, req *http.Request) {
	r.listsHandler.UpdateIP(w, req)
}
func (r *Router) handleDeleteIPGroup(w http.ResponseWriter, req *http.Request) {
	r.listsHandler.DeleteIP(w, req)
}
func (r *Router) handleAddIPEntries(w http.ResponseWriter, req *http.Request) {
	r.listsHandler.AddIPEntries(w, req)
}
func (r *Router) handleRemoveIPEntries(w http.ResponseWriter, req *http.Request) {
	r.listsHandler.RemoveIPEntries(w, req)
}

// RFC Feature route handlers

// handleListRFCFeatures routes GET /api/v1/rfc/features to the RFC handler
func (r *Router) handleListRFCFeatures(w http.ResponseWriter, req *http.Request) {
	r.rfcHandler.HandleListRFCFeatures(w, req)
}

// handleCreateRFCFeature routes POST /api/v1/rfc/features to the RFC handler
func (r *Router) handleCreateRFCFeature(w http.ResponseWriter, req *http.Request) {
	r.rfcHandler.HandleCreateRFCFeature(w, req)
}

// handleGetRFCFeature routes GET /api/v1/rfc/features/{id} to the RFC handler
func (r *Router) handleGetRFCFeature(w http.ResponseWriter, req *http.Request) {
	r.rfcHandler.HandleGetRFCFeature(w, req)
}

// handleUpdateRFCFeature routes PUT /api/v1/rfc/features/{id} to the RFC handler
func (r *Router) handleUpdateRFCFeature(w http.ResponseWriter, req *http.Request) {
	r.rfcHandler.HandleUpdateRFCFeature(w, req)
}

// handleDeleteRFCFeature routes DELETE /api/v1/rfc/features/{id} to the RFC handler
func (r *Router) handleDeleteRFCFeature(w http.ResponseWriter, req *http.Request) {
	r.rfcHandler.HandleDeleteRFCFeature(w, req)
}

// handleFilterRFCFeatures routes POST /api/v1/rfc/features/filter to the RFC handler
func (r *Router) handleFilterRFCFeatures(w http.ResponseWriter, req *http.Request) {
	r.rfcHandler.HandleFilterRFCFeatures(w, req)
}

// handleBulkCreateRFCFeatures routes POST /api/v1/rfc/features/bulk to the RFC handler
func (r *Router) handleBulkCreateRFCFeatures(w http.ResponseWriter, req *http.Request) {
	r.rfcHandler.HandleBulkCreateRFCFeatures(w, req)
}

// handleBulkUpdateRFCFeatures routes PUT /api/v1/rfc/features/bulk to the RFC handler
func (r *Router) handleBulkUpdateRFCFeatures(w http.ResponseWriter, req *http.Request) {
	r.rfcHandler.HandleBulkUpdateRFCFeatures(w, req)
}

// handleTestRFCFeature routes POST /api/v1/rfc/features/test to the RFC handler
func (r *Router) handleTestRFCFeature(w http.ResponseWriter, req *http.Request) {
	r.rfcHandler.HandleTestRFCFeature(w, req)
}

// handleExportRFCFeatures routes GET /api/v1/rfc/features/export to the RFC handler
func (r *Router) handleExportRFCFeatures(w http.ResponseWriter, req *http.Request) {
	r.rfcHandler.HandleExportRFCFeatures(w, req)
}

// handleImportRFCFeatures routes POST /api/v1/rfc/features/import to the RFC handler
func (r *Router) handleImportRFCFeatures(w http.ResponseWriter, req *http.Request) {
	r.rfcHandler.HandleImportRFCFeatures(w, req)
}

// RFC Feature Rule route handlers

// handleListRFCFeatureRules routes GET /api/v1/rfc/rules to the RFC handler
func (r *Router) handleListRFCFeatureRules(w http.ResponseWriter, req *http.Request) {
	r.rfcHandler.HandleListRFCFeatureRules(w, req)
}

// handleCreateRFCFeatureRule routes POST /api/v1/rfc/rules to the RFC handler
func (r *Router) handleCreateRFCFeatureRule(w http.ResponseWriter, req *http.Request) {
	r.rfcHandler.HandleCreateRFCFeatureRule(w, req)
}

// handleGetRFCFeatureRule routes GET /api/v1/rfc/rules/{id} to the RFC handler
func (r *Router) handleGetRFCFeatureRule(w http.ResponseWriter, req *http.Request) {
	r.rfcHandler.HandleGetRFCFeatureRule(w, req)
}

// handleUpdateRFCFeatureRule routes PUT /api/v1/rfc/rules/{id} to the RFC handler
func (r *Router) handleUpdateRFCFeatureRule(w http.ResponseWriter, req *http.Request) {
	r.rfcHandler.HandleUpdateRFCFeatureRule(w, req)
}

// handleDeleteRFCFeatureRule routes DELETE /api/v1/rfc/rules/{id} to the RFC handler
func (r *Router) handleDeleteRFCFeatureRule(w http.ResponseWriter, req *http.Request) {
	r.rfcHandler.HandleDeleteRFCFeatureRule(w, req)
}

// handleFilterRFCFeatureRules routes POST /api/v1/rfc/rules/filter to the RFC handler
func (r *Router) handleFilterRFCFeatureRules(w http.ResponseWriter, req *http.Request) {
	r.rfcHandler.HandleFilterRFCFeatureRules(w, req)
}

// handleBulkCreateRFCFeatureRules routes POST /api/v1/rfc/rules/bulk to the RFC handler
func (r *Router) handleBulkCreateRFCFeatureRules(w http.ResponseWriter, req *http.Request) {
	r.rfcHandler.HandleBulkCreateRFCFeatureRules(w, req)
}

// handleBulkUpdateRFCFeatureRules routes PUT /api/v1/rfc/rules/bulk to the RFC handler
func (r *Router) handleBulkUpdateRFCFeatureRules(w http.ResponseWriter, req *http.Request) {
	r.rfcHandler.HandleBulkUpdateRFCFeatureRules(w, req)
}

// handleTestRFCFeatureRule routes POST /api/v1/rfc/rules/test to the RFC handler
func (r *Router) handleTestRFCFeatureRule(w http.ResponseWriter, req *http.Request) {
	r.rfcHandler.HandleTestRFCFeatureRule(w, req)
}

// handleExportRFCFeatureRules routes GET /api/v1/rfc/rules/export to the RFC handler
func (r *Router) handleExportRFCFeatureRules(w http.ResponseWriter, req *http.Request) {
	r.rfcHandler.HandleExportRFCFeatureRules(w, req)
}

// handleImportRFCFeatureRules routes POST /api/v1/rfc/rules/import to the RFC handler
func (r *Router) handleImportRFCFeatureRules(w http.ResponseWriter, req *http.Request) {
	r.rfcHandler.HandleImportRFCFeatureRules(w, req)
}

// Placeholder handlers - will be implemented in user story phases

func (r *Router) commandsHandler(w http.ResponseWriter, req *http.Request) {
	w.WriteHeader(http.StatusNotImplemented)
}

func (r *Router) commandHandler(w http.ResponseWriter, req *http.Request) {
	w.WriteHeader(http.StatusNotImplemented)
}

func (r *Router) firmwareHandler(w http.ResponseWriter, req *http.Request) {
	w.WriteHeader(http.StatusNotImplemented)
}
