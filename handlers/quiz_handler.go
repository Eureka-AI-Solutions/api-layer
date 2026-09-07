package handlers

import (
	"errors"

	"github.com/dimmig/api/internal/sse"
	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/models/responses"
	"github.com/dimmig/api/services"
	"github.com/dimmig/api/services/service_interfaces"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type QuizHandler struct {
	quizService service_interfaces.QuizServiceInterface
}

func NewQuizHandler(quizService service_interfaces.QuizServiceInterface) *QuizHandler {
	return &QuizHandler{quizService: quizService}
}

func (h *QuizHandler) Create(g *gin.Context) {
	userID := g.GetString("user_id")
	if userID == "" {
		g.JSON(401, gin.H{"error": "missing user id"})
		return
	}

	var payload requests.CreateQuizRequest
	if err := g.ShouldBindJSON(&payload); err != nil {
		g.JSON(400, gin.H{"error": "invalid request payload"})
		return
	}

	quiz, err := h.quizService.Create(g.Request.Context(), userID, &payload)
	if err != nil {
		writeQuizError(g, err)
		return
	}

	g.JSON(201, responses.QuizCreateResponse{ID: quiz.ID.String(), Status: string(quiz.Status)})
}

func (h *QuizHandler) List(g *gin.Context) {
	userID := g.GetString("user_id")
	if userID == "" {
		g.JSON(401, gin.H{"error": "missing user id"})
		return
	}

	quizzes, err := h.quizService.List(g.Request.Context(), userID)
	if err != nil {
		g.JSON(500, gin.H{"error": "failed to list quizzes"})
		return
	}

	out := make([]responses.QuizListItem, len(quizzes))
	for i, q := range quizzes {
		out[i] = responses.QuizListItem{
			ID:           q.ID.String(),
			Title:        q.Title,
			Status:       string(q.Status),
			NumQuestions: q.NumQuestions,
			Difficulty:   q.Difficulty,
			CreatedAt:    q.CreatedAt,
		}
	}
	g.JSON(200, out)
}

func (h *QuizHandler) Get(g *gin.Context) {
	userID := g.GetString("user_id")
	if userID == "" {
		g.JSON(401, gin.H{"error": "missing user id"})
		return
	}

	quizID := g.Param("quiz_id")
	quiz, hasAttempt, err := h.quizService.Get(g.Request.Context(), quizID, userID)
	if err != nil {
		writeQuizError(g, err)
		return
	}

	reveal := hasAttempt || g.Query("review") == "true"
	g.JSON(200, buildQuizDetail(quiz, reveal))
}

func (h *QuizHandler) Submit(g *gin.Context) {
	userID := g.GetString("user_id")
	if userID == "" {
		g.JSON(401, gin.H{"error": "missing user id"})
		return
	}

	quizID := g.Param("quiz_id")
	var payload requests.SubmitQuizRequest
	if err := g.ShouldBindJSON(&payload); err != nil {
		g.JSON(400, gin.H{"error": "invalid request payload"})
		return
	}

	result, err := h.quizService.Submit(g.Request.Context(), quizID, userID, payload.Answers)
	if err != nil {
		writeQuizError(g, err)
		return
	}
	g.JSON(200, result)
}

func (h *QuizHandler) Attempts(g *gin.Context) {
	userID := g.GetString("user_id")
	if userID == "" {
		g.JSON(401, gin.H{"error": "missing user id"})
		return
	}

	quizID := g.Param("quiz_id")
	attempts, err := h.quizService.Attempts(g.Request.Context(), quizID, userID)
	if err != nil {
		writeQuizError(g, err)
		return
	}

	out := make([]responses.QuizAttemptSummary, len(attempts))
	for i, a := range attempts {
		out[i] = responses.QuizAttemptSummary{
			ID:          a.ID.String(),
			Score:       a.Score,
			Total:       a.Total,
			SubmittedAt: a.SubmittedAt,
		}
	}
	g.JSON(200, out)
}

func (h *QuizHandler) Delete(g *gin.Context) {
	userID := g.GetString("user_id")
	if userID == "" {
		g.JSON(401, gin.H{"error": "missing user id"})
		return
	}

	quizID := g.Param("quiz_id")
	if err := h.quizService.Delete(g.Request.Context(), quizID, userID); err != nil {
		writeQuizError(g, err)
		return
	}
	g.JSON(200, gin.H{"status": "ok"})
}

func (h *QuizHandler) Stream(g *gin.Context) {
	userID := g.GetString("user_id")
	if userID == "" {
		g.JSON(401, gin.H{"error": "missing user id"})
		return
	}

	quizID := g.Param("quiz_id")
	if _, _, err := h.quizService.Get(g.Request.Context(), quizID, userID); err != nil {
		writeQuizError(g, err)
		return
	}

	g.Header("Content-Type", "text/event-stream")
	g.Header("Cache-Control", "no-cache")
	g.Header("Connection", "keep-alive")
	g.Header("X-Accel-Buffering", "no")

	channel := "quiz:" + quizID
	statusChan := make(chan sse.StreamMessage, 10)
	sse.Manager.AddConnection(channel, statusChan)
	defer sse.Manager.RemoveConnection(channel, statusChan)

	g.SSEvent("connected", quizID)
	g.Writer.Flush()

	for {
		select {
		case msg := <-statusChan:
			if msg.Type == "status" {
				g.SSEvent("status", msg.Content)
				g.Writer.Flush()
				return
			}
		case <-g.Request.Context().Done():
			return
		}
	}
}

func buildQuizDetail(quiz *models.Quiz, reveal bool) responses.QuizDetail {
	detail := responses.QuizDetail{
		ID:           quiz.ID.String(),
		Title:        quiz.Title,
		Status:       string(quiz.Status),
		Difficulty:   quiz.Difficulty,
		Topic:        quiz.Topic,
		NumQuestions: quiz.NumQuestions,
		Questions:    make([]responses.QuizQuestionView, len(quiz.Questions)),
	}

	for i, q := range quiz.Questions {
		view := responses.QuizQuestionView{Position: q.Position, Stem: q.Stem, Options: q.Options}
		if reveal {
			correctIndex := q.CorrectIndex
			view.CorrectIndex = &correctIndex
			view.Explanation = q.Explanation
			view.Source = &responses.QuizSource{
				DocumentID: nilableUUID(q.SourceDocumentID),
				ChunkID:    q.SourceChunkID,
				StartChar:  q.SourceStartChar,
				EndChar:    q.SourceEndChar,
			}
		}
		detail.Questions[i] = view
	}
	return detail
}

func nilableUUID(id uuid.UUID) string {
	if id == uuid.Nil {
		return ""
	}
	return id.String()
}

func writeQuizError(g *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrQuizForbidden), errors.Is(err, services.ErrQuizDocumentForbidden):
		g.JSON(403, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrQuizNotFound), errors.Is(err, services.ErrQuizDocumentNotFound):
		g.JSON(404, gin.H{"error": err.Error()})
	case errors.Is(err, services.ErrQuizValidation),
		errors.Is(err, services.ErrQuizDocumentNotReady),
		errors.Is(err, services.ErrQuizNotReady),
		errors.Is(err, services.ErrQuizAnswerCount):
		g.JSON(400, gin.H{"error": err.Error()})
	default:
		g.JSON(500, gin.H{"error": "quiz operation failed"})
	}
}
