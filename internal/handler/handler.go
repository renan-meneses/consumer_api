package handler

import (
    "encoding/json"
    "errors"
    "net/http"
    "regexp"
    "strings"

    "github.com/renanmeneses/brasil-consulta-api/internal/httpclient"
    "github.com/renanmeneses/brasil-consulta-api/internal/model"
    "github.com/renanmeneses/brasil-consulta-api/internal/service"
)

var (
    cepRegex  = regexp.MustCompile(`^\d{8}$`)
    cnpjRegex = regexp.MustCompile(`^\d{14}$`)
    dddRegex  = regexp.MustCompile(`^\d{2}$`)
    yearRegex = regexp.MustCompile(`^\d{4}$`)
)

type Handler struct {
    service *service.ConsultaService
}

func NewHandler(service *service.ConsultaService) *Handler {
    return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
    mux.HandleFunc("GET /health", h.health)
    mux.HandleFunc("GET /api/v1/cep/", h.getCEP)
    mux.HandleFunc("GET /api/v1/cep-v2/", h.getCEPV2)
    mux.HandleFunc("GET /api/v1/cnpj/", h.getCNPJ)
    mux.HandleFunc("GET /api/v1/banks", h.listBanks)
    mux.HandleFunc("GET /api/v1/banks/", h.getBankByCode)
    mux.HandleFunc("GET /api/v1/ddd/", h.getDDD)
    mux.HandleFunc("GET /api/v1/holidays/", h.getHolidays)
}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
    writeJSON(w, http.StatusOK, model.HealthResponse{
        Status:  "ok",
        Service: "brasil-consulta-api",
    })
}

func (h *Handler) getCEP(w http.ResponseWriter, r *http.Request) {
    cep := pathParam(r, "/api/v1/cep/")
    cep = onlyDigits(cep)
    if !cepRegex.MatchString(cep) {
        writeError(w, http.StatusBadRequest, "CEP deve conter exatamente 8 dígitos")
        return
    }

    response, err := h.service.GetCEP(r.Context(), cep)
    if err != nil {
        handleServiceError(w, err)
        return
    }

    writeJSON(w, http.StatusOK, response)
}

func (h *Handler) getCEPV2(w http.ResponseWriter, r *http.Request) {
    cep := pathParam(r, "/api/v1/cep-v2/")
    cep = onlyDigits(cep)
    if !cepRegex.MatchString(cep) {
        writeError(w, http.StatusBadRequest, "CEP deve conter exatamente 8 dígitos")
        return
    }

    response, err := h.service.GetCEPV2(r.Context(), cep)
    if err != nil {
        handleServiceError(w, err)
        return
    }

    writeJSON(w, http.StatusOK, response)
}

func (h *Handler) getCNPJ(w http.ResponseWriter, r *http.Request) {
    cnpj := pathParam(r, "/api/v1/cnpj/")
    cnpj = onlyDigits(cnpj)
    if !cnpjRegex.MatchString(cnpj) {
        writeError(w, http.StatusBadRequest, "CNPJ deve conter exatamente 14 dígitos")
        return
    }

    response, err := h.service.GetCNPJ(r.Context(), cnpj)
    if err != nil {
        handleServiceError(w, err)
        return
    }

    writeJSON(w, http.StatusOK, response)
}

func (h *Handler) listBanks(w http.ResponseWriter, r *http.Request) {
    response, err := h.service.ListBanks(r.Context())
    if err != nil {
        handleServiceError(w, err)
        return
    }

    writeJSON(w, http.StatusOK, response)
}

func (h *Handler) getBankByCode(w http.ResponseWriter, r *http.Request) {
    code := pathParam(r, "/api/v1/banks/")
    if strings.TrimSpace(code) == "" {
        writeError(w, http.StatusBadRequest, "Código do banco é obrigatório")
        return
    }

    response, err := h.service.GetBankByCode(r.Context(), code)
    if err != nil {
        handleServiceError(w, err)
        return
    }

    writeJSON(w, http.StatusOK, response)
}

func (h *Handler) getDDD(w http.ResponseWriter, r *http.Request) {
    ddd := pathParam(r, "/api/v1/ddd/")
    ddd = onlyDigits(ddd)
    if !dddRegex.MatchString(ddd) {
        writeError(w, http.StatusBadRequest, "DDD deve conter exatamente 2 dígitos")
        return
    }

    response, err := h.service.GetDDD(r.Context(), ddd)
    if err != nil {
        handleServiceError(w, err)
        return
    }

    writeJSON(w, http.StatusOK, response)
}

func (h *Handler) getHolidays(w http.ResponseWriter, r *http.Request) {
    year := pathParam(r, "/api/v1/holidays/")
    if !yearRegex.MatchString(year) {
        writeError(w, http.StatusBadRequest, "Ano deve conter 4 dígitos")
        return
    }

    response, err := h.service.GetHolidays(r.Context(), year)
    if err != nil {
        handleServiceError(w, err)
        return
    }

    writeJSON(w, http.StatusOK, response)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
    w.Header().Set("Content-Type", "application/json; charset=utf-8")
    w.WriteHeader(status)
    _ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
    writeJSON(w, status, model.ErrorResponse{Message: message})
}

func handleServiceError(w http.ResponseWriter, err error) {
    var requestError *httpclient.RequestError
    if errors.As(err, &requestError) {
        writeJSON(w, requestError.StatusCode, model.ErrorResponse{
            Message: requestError.Message,
            Type:    requestError.Type,
            Name:    requestError.Name,
        })
        return
    }

    writeError(w, http.StatusInternalServerError, "erro interno ao processar a requisição")
}

func pathParam(r *http.Request, prefix string) string {
    return strings.Trim(strings.TrimPrefix(r.URL.Path, prefix), "/")
}

func onlyDigits(value string) string {
    replacer := strings.NewReplacer(".", "", "-", "", "/", "", " ", "")
    return replacer.Replace(value)
}
