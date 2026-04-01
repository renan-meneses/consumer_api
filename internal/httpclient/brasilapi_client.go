package httpclient

import (
    "context"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "strings"

    "github.com/renanmeneses/brasil-consulta-api/internal/model"
)

type BrasilAPIClient struct {
    client  *http.Client
    baseURL string
}

func NewBrasilAPIClient(client *http.Client, baseURL string) *BrasilAPIClient {
    return &BrasilAPIClient{
        client:  client,
        baseURL: strings.TrimRight(baseURL, "/"),
    }
}

func (c *BrasilAPIClient) Get(ctx context.Context, path string, target any) error {
    request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
    if err != nil {
        return fmt.Errorf("build request: %w", err)
    }

    request.Header.Set("Accept", "application/json")

    response, err := c.client.Do(request)
    if err != nil {
        return fmt.Errorf("perform request: %w", err)
    }
    defer response.Body.Close()

    body, err := io.ReadAll(response.Body)
    if err != nil {
        return fmt.Errorf("read response body: %w", err)
    }

    if response.StatusCode >= http.StatusBadRequest {
        apiErr := model.ErrorResponse{}
        if json.Unmarshal(body, &apiErr) == nil && apiErr.Message != "" {
            return &RequestError{
                StatusCode: response.StatusCode,
                Message:    apiErr.Message,
                Type:       apiErr.Type,
                Name:       apiErr.Name,
            }
        }

        return &RequestError{
            StatusCode: response.StatusCode,
            Message:    string(body),
        }
    }

    if err := json.Unmarshal(body, target); err != nil {
        return fmt.Errorf("decode response: %w", err)
    }

    return nil
}

type RequestError struct {
    StatusCode int
    Message    string
    Type       string
    Name       string
}

func (e *RequestError) Error() string {
    return e.Message
}
