package v1

import (
	"github.com/gin-gonic/gin"

	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/middleware"
	"github.com/whxwfx/hxgoai-scaffold/internal/controller/restapi/v1/authorized"
	"github.com/whxwfx/hxgoai-scaffold/internal/usecase"
)

type PilotRoutes struct {
	Communications *authorized.CommunicationsAPI
	Delivery       *authorized.DeliveryAPI
	CallRecords    *authorized.CallRecordsAPI
	Automation     *authorized.AutomationAPI
	RuleExecution  *authorized.RuleExecutionAPI
}

func NewPilotRoutes(communications usecase.Communications, delivery usecase.Delivery, callrecords usecase.CallRecords, automation usecase.Automation, ruleexecution usecase.RuleExecution) *PilotRoutes {
	return &PilotRoutes{
		Communications: &authorized.CommunicationsAPI{UseCase: communications},
		Delivery:       &authorized.DeliveryAPI{UseCase: delivery},
		CallRecords:    &authorized.CallRecordsAPI{UseCase: callrecords},
		Automation:     &authorized.AutomationAPI{UseCase: automation},
		RuleExecution:  &authorized.RuleExecutionAPI{UseCase: ruleexecution},
	}
}
func (v *PilotRoutes) mount(crm *gin.RouterGroup, access usecase.Access) {
	if v == nil {
		return
	}
	communication := crm.Group("/communication")
	automation := crm.Group("/automation")
	communication.POST("/callers", middleware.Require(access, "crm.communication", "identify"), authorized.SalesAudit, v.Communications.Identify)
	communication.POST("/inbound", middleware.Require(access, "crm.communication", "receive"), authorized.SalesAudit, v.Communications.Receive)
	communication.POST("/calls", middleware.Require(access, "crm.communication", "dial"), authorized.SalesAudit, v.Communications.Dial)
	communication.POST("/replies", middleware.Require(access, "crm.communication", "reply"), authorized.SalesAudit, v.Communications.Reply)
	communication.GET("/sessions/:id", middleware.Require(access, "crm.communication", "read"), authorized.SalesAudit, v.Communications.Get)
	communication.GET("/sessions", middleware.Require(access, "crm.communication", "read"), authorized.SalesAudit, v.Communications.List)
	communication.POST("/sessions/:id/reviews", middleware.Require(access, "crm.communication", "review"), authorized.SalesAudit, v.Communications.Review)
	communication.POST("/sessions/:id/stop", middleware.Require(access, "crm.communication", "stop"), authorized.SalesAudit, v.Communications.Stop)
	communication.POST("/sessions/:id/dispatch", middleware.Require(access, "crm.communication", "dispatch"), authorized.SalesAudit, v.Delivery.Send)
	communication.POST("/sessions/:id/reconcile", middleware.Require(access, "crm.communication", "reconcile"), authorized.SalesAudit, v.Delivery.Reconcile)
	communication.POST("/sessions/:id/recording", middleware.Require(access, "crm.communication", "record"), authorized.SalesAudit, v.CallRecords.Record)
	communication.POST("/sessions/:id/transcripts", middleware.Require(access, "crm.communication", "transcribe"), authorized.SalesAudit, v.CallRecords.Transcript)
	communication.GET("/sessions/:id/playback", middleware.Require(access, "crm.communication", "play"), authorized.SalesAudit, v.CallRecords.Play)
	communication.GET("/sessions/:id/export", middleware.Require(access, "crm.communication", "export"), authorized.SalesAudit, v.CallRecords.Export)
	communication.POST("/sessions/:id/erase", middleware.Require(access, "crm.communication", "record"), authorized.SalesAudit, v.CallRecords.Erase)
	communication.POST("/sessions/:id/summaries", middleware.Require(access, "crm.communication", "summarize"), authorized.SalesAudit, v.CallRecords.Draft)
	communication.GET("/summaries/:id", middleware.Require(access, "crm.communication", "summary"), authorized.SalesAudit, v.CallRecords.Summary)
	communication.POST("/summaries/:id/decisions", middleware.Require(access, "crm.communication", "review"), authorized.SalesAudit, v.CallRecords.Decide)
	automation.POST("/rules", middleware.Require(access, "crm.automation", "define"), authorized.SalesAudit, v.Automation.Create)
	automation.GET("/rules/:id", middleware.Require(access, "crm.automation", "read"), authorized.SalesAudit, v.Automation.Get)
	automation.POST("/rules/:id/simulations", middleware.Require(access, "crm.automation", "simulate"), authorized.SalesAudit, v.Automation.Simulate)
	automation.POST("/rules/:id/reviews", middleware.Require(access, "crm.automation", "publish"), authorized.SalesAudit, v.Automation.Review)
	automation.POST("/rules/:id/activation", middleware.Require(access, "crm.automation", "execute"), authorized.SalesAudit, v.Automation.Activate)
	automation.POST("/rules/:id/stop", middleware.Require(access, "crm.automation", "stop"), authorized.SalesAudit, v.Automation.Stop)
	automation.POST("/rules/:id/runs", middleware.Require(access, "crm.automation", "execute"), authorized.SalesAudit, v.RuleExecution.Run)
	automation.GET("/rules/:id/runs", middleware.Require(access, "crm.automation", "read"), authorized.SalesAudit, v.RuleExecution.Runs)
	automation.POST("/runs/:id/compensation", middleware.Require(access, "crm.automation", "compensate"), authorized.SalesAudit, v.RuleExecution.Compensate)
}
