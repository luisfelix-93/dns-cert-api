package handler

import (
	"encoding/json"
	"net/http"
	"dns-cert-api/pkg/analysis"
	"github.com/go-chi/chi/v5"
)

type AnalysisHandler struct {
	service analysis.Service
}

func NewAnalysisHandler(s analysis.Service) *AnalysisHandler {
	return &AnalysisHandler{
		service: s,
	}
}

type analyzeRequest struct {
	Target string `json: "target"`
}

func (h *AnalysisHandler) Analyze(w http.ResponseWriter, r *http.Request) {
	var req analyzeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Corpo da requisição inválido")
		return
	}

	if req.Target == "" {
		respondWithError(w, http.StatusBadRequest, "O campo 'target' é obrigatório")
		return
	}

	result, err := h.service.Analyze(r.Context(), req.Target)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Erro ao processar a análise")
		return
	}

	respondWithJSON(w, http.StatusOK, result)
}

func (h *AnalysisHandler) GetHistory(w http.ResponseWriter, r *http.Request) {

	target := chi.URLParam(r, "target")
	if target == "" {
		respondWithError(w, http.StatusBadRequest, "O parâmetro 'target' é obrigatório")
		return
	}

	results, err := h.service.GetHistory(r.Context(), target)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Erro ao obter o histórico de análise")
		return
	}

	respondWithJSON(w, http.StatusOK, results)
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, _ := json.Marshal(payload)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, map[string]string{"error": message})
}