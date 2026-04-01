package model

type ErrorResponse struct {
    Message string `json:"message"`
    Type    string `json:"type,omitempty"`
    Name    string `json:"name,omitempty"`
}

type HealthResponse struct {
    Status  string `json:"status"`
    Service string `json:"service"`
}

type Address struct {
    CEP          string `json:"cep"`
    State        string `json:"state"`
    City         string `json:"city"`
    Neighborhood string `json:"neighborhood"`
    Street       string `json:"street"`
    Service      string `json:"service"`
}

type Coordinates struct {
    Longitude string `json:"longitude"`
    Latitude  string `json:"latitude"`
}

type Location struct {
    Type        string      `json:"type"`
    Coordinates Coordinates `json:"coordinates"`
}

type AddressV2 struct {
    CEP          string   `json:"cep"`
    State        string   `json:"state"`
    City         string   `json:"city"`
    Neighborhood string   `json:"neighborhood"`
    Street       string   `json:"street"`
    Service      string   `json:"service"`
    Location     Location `json:"location"`
}

type Bank struct {
    ISPB     string `json:"ispb"`
    Name     string `json:"name"`
    Code     int    `json:"code"`
    FullName string `json:"fullName"`
}

type DDDInfo struct {
    State  string   `json:"state"`
    Cities []string `json:"cities"`
}

type Holiday struct {
    Date string `json:"date"`
    Name string `json:"name"`
    Type string `json:"type"`
}

type CNPJ struct {
    CNPJ                string `json:"cnpj"`
    RazaoSocial         string `json:"razao_social"`
    NomeFantasia        string `json:"nome_fantasia"`
    DescricaoSituacao   string `json:"descricao_situacao_cadastral"`
    DataInicioAtividade string `json:"data_inicio_atividade"`
    UF                  string `json:"uf"`
    Municipio           string `json:"municipio"`
    CEP                 string `json:"cep"`
    Logradouro          string `json:"logradouro"`
    Numero              string `json:"numero"`
    Email               string `json:"email"`
    DDDTelefone1        string `json:"ddd_telefone_1"`
}
