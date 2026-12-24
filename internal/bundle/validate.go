package bundle

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Registry is the official MCP Registry.
const Registry = "https://registry.modelcontextprotocol.io"

// ErrUnreachable says the registry gave no verdict: it could not be reached,
// or it answered with something other than a verdict. The file was not
// validated, which is different from the file being wrong.
var ErrUnreachable = errors.New("the registry could not be asked")

// Validate asks a registry whether it would accept a server.json, without
// publishing it. The registry checks the file against its published schema
// and against its own rules. It returns what the registry objects to, one
// line for each objection; none means the file is valid.
//
// It is the request "mcp-publisher validate" sends: POST /v0/validate.
func Validate(ctx context.Context, registry string, serverJSON []byte) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimSuffix(registry, "/")+"/v0/validate", bytes.NewReader(serverJSON))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnreachable, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnreachable, err)
	}

	switch resp.StatusCode {
	case http.StatusOK:
		// The verdict, with the rules that were broken.
		var verdict struct {
			Valid  *bool `json:"valid"`
			Issues []struct {
				Path     string `json:"path"`
				Message  string `json:"message"`
				Severity string `json:"severity"`
			} `json:"issues"`
		}
		if err := json.Unmarshal(body, &verdict); err != nil || verdict.Valid == nil {
			return nil, fmt.Errorf("%w: it answered 200 with no verdict", ErrUnreachable)
		}
		var objections []string
		for _, issue := range verdict.Issues {
			if issue.Severity == "error" || !*verdict.Valid {
				objections = append(objections, strings.TrimSpace(issue.Path+": "+issue.Message))
			}
		}
		if !*verdict.Valid && len(objections) == 0 {
			objections = []string{"the registry calls the file invalid and gives no reason"}
		}
		return objections, nil
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		// The file does not have the shape the schema asks for.
		var problem struct {
			Detail string `json:"detail"`
			Errors []struct {
				Location string `json:"location"`
				Message  string `json:"message"`
			} `json:"errors"`
		}
		if err := json.Unmarshal(body, &problem); err != nil {
			return nil, fmt.Errorf("%w: it answered %d", ErrUnreachable, resp.StatusCode)
		}
		var objections []string
		for _, e := range problem.Errors {
			objections = append(objections, strings.TrimSpace(strings.TrimPrefix(e.Location, "body.")+": "+e.Message))
		}
		if len(objections) == 0 {
			objections = []string{fmt.Sprintf("the registry answered %d: %s", resp.StatusCode, problem.Detail)}
		}
		return objections, nil
	default:
		return nil, fmt.Errorf("%w: it answered %d", ErrUnreachable, resp.StatusCode)
	}
}
