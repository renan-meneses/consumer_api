package service

import (
    "context"
    "fmt"

    "github.com/renanmeneses/brasil-consulta-api/internal/httpclient"
    "github.com/renanmeneses/brasil-consulta-api/internal/model"
)

type ConsultaService struct {
    client *httpclient.BrasilAPIClient
}

func NewConsultaService(client *httpclient.BrasilAPIClient) *ConsultaService {
    return &ConsultaService{client: client}
}

func (s *ConsultaService) GetCEP(ctx context.Context, cep string) (*model.Address, error) {
    response := &model.Address{}
    if err := s.client.Get(ctx, fmt.Sprintf("/cep/v1/%s", cep), response); err != nil {
        return nil, err
    }

    return response, nil
}

func (s *ConsultaService) GetCEPV2(ctx context.Context, cep string) (*model.AddressV2, error) {
    response := &model.AddressV2{}
    if err := s.client.Get(ctx, fmt.Sprintf("/cep/v2/%s", cep), response); err != nil {
        return nil, err
    }

    return response, nil
}

func (s *ConsultaService) GetBankByCode(ctx context.Context, code string) (*model.Bank, error) {
    response := &model.Bank{}
    if err := s.client.Get(ctx, fmt.Sprintf("/banks/v1/%s", code), response); err != nil {
        return nil, err
    }

    return response, nil
}

func (s *ConsultaService) ListBanks(ctx context.Context) ([]model.Bank, error) {
    response := make([]model.Bank, 0)
    if err := s.client.Get(ctx, "/banks/v1", &response); err != nil {
        return nil, err
    }

    return response, nil
}

func (s *ConsultaService) GetDDD(ctx context.Context, ddd string) (*model.DDDInfo, error) {
    response := &model.DDDInfo{}
    if err := s.client.Get(ctx, fmt.Sprintf("/ddd/v1/%s", ddd), response); err != nil {
        return nil, err
    }

    return response, nil
}

func (s *ConsultaService) GetHolidays(ctx context.Context, year string) ([]model.Holiday, error) {
    response := make([]model.Holiday, 0)
    if err := s.client.Get(ctx, fmt.Sprintf("/feriados/v1/%s", year), &response); err != nil {
        return nil, err
    }

    return response, nil
}

func (s *ConsultaService) GetCNPJ(ctx context.Context, cnpj string) (*model.CNPJ, error) {
    response := &model.CNPJ{}
    if err := s.client.Get(ctx, fmt.Sprintf("/cnpj/v1/%s", cnpj), response); err != nil {
        return nil, err
    }

    return response, nil
}
