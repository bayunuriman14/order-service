package handler

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/bayunuriman14/order-service/internal/model"
	"github.com/bayunuriman14/order-service/internal/repository"
	"github.com/bayunuriman14/order-service/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type JobHandler struct {
	jobs    *repository.JobRepository
	settle  *service.SettlementJobService
	jobsMgr *service.JobManager
}

func NewJobHandler(
	jobs *repository.JobRepository,
	settle *service.SettlementJobService,
	jm *service.JobManager,
) *JobHandler {
	return &JobHandler{jobs: jobs, settle: settle, jobsMgr: jm}
}

func (h *JobHandler) StartSettlement(c *gin.Context) {
	j, err := h.settle.StartSettlementJob(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusAccepted, model.StartSettlementJobResponse{JobID: j.ID})
}

func (h *JobHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid job id"})
		return
	}

	j, err := h.jobs.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "query failed"})
		return
	}
	if j == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "job not found"})
		return
	}

	resp := *j
	if resp.Status == model.JobCompleted && resp.CSVDownloadPath != nil && *resp.CSVDownloadPath != "" {
		u := "/jobs/" + id.String() + "/download"
		resp.DownloadURL = &u
	}

	c.JSON(http.StatusOK, resp)
}

func (h *JobHandler) Cancel(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid job id"})
		return
	}

	j, err := h.jobs.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "query failed"})
		return
	}
	if j == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "job not found"})
		return
	}
	if j.Status != model.JobRunning {
		c.JSON(http.StatusConflict, gin.H{"error": "job is not running"})
		return
	}

	if !h.jobsMgr.Cancel(id) {
		c.JSON(http.StatusConflict, gin.H{"error": "job is not active on this instance"})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"status": "cancellation requested"})
}

func (h *JobHandler) DownloadCSV(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid job id"})
		return
	}

	j, err := h.jobs.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "query failed"})
		return
	}
	if j == nil || j.Status != model.JobCompleted || j.CSVDownloadPath == nil || *j.CSVDownloadPath == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "file not available"})
		return
	}

	path := *j.CSVDownloadPath
	if st, err := os.Stat(path); err != nil || st.IsDir() {
		c.JSON(http.StatusNotFound, gin.H{"error": "file not found on disk"})
		return
	}

	c.Header("Content-Disposition", "attachment; filename="+filepath.Base(path))
	c.Header("Content-Type", "text/csv")
	c.File(path)
}
