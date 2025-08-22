package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"bytes"

	"github.com/apimanagementclient/mcp-server/config"
	"github.com/apimanagementclient/mcp-server/models"
	"github.com/mark3labs/mcp-go/mcp"
)

func Subscription_createorupdateHandler(cfg *config.APIConfig) func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args, ok := request.Params.Arguments.(map[string]any)
		if !ok {
			return mcp.NewToolResultError("Invalid arguments object"), nil
		}
		sidVal, ok := args["sid"]
		if !ok {
			return mcp.NewToolResultError("Missing required path parameter: sid"), nil
		}
		sid, ok := sidVal.(string)
		if !ok {
			return mcp.NewToolResultError("Invalid path parameter: sid"), nil
		}
		queryParams := make([]string, 0)
		if val, ok := args["notify"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("notify=%v", val))
		}
		if val, ok := args["api-version"]; ok {
			queryParams = append(queryParams, fmt.Sprintf("api-version=%v", val))
		}
		queryString := ""
		if len(queryParams) > 0 {
			queryString = "?" + strings.Join(queryParams, "&")
		}
		// Create properly typed request body using the generated schema
		var requestBody models.SubscriptionCreateParameters
		
		// Optimized: Single marshal/unmarshal with JSON tags handling field mapping
		if argsJSON, err := json.Marshal(args); err == nil {
			if err := json.Unmarshal(argsJSON, &requestBody); err != nil {
				return mcp.NewToolResultError(fmt.Sprintf("Failed to convert arguments to request type: %v", err)), nil
			}
		} else {
			return mcp.NewToolResultError(fmt.Sprintf("Failed to marshal arguments: %v", err)), nil
		}
		
		bodyBytes, err := json.Marshal(requestBody)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to encode request body", err), nil
		}
		url := fmt.Sprintf("%s/subscriptions/%s%s", cfg.BaseURL, sid, queryString)
		req, err := http.NewRequest("PUT", url, bytes.NewBuffer(bodyBytes))
		req.Header.Set("Content-Type", "application/json")
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to create request", err), nil
		}
		// Set authentication based on auth type
		// Fallback to single auth parameter
		if cfg.APIKey != "" {
			req.Header.Set("Authorization", cfg.APIKey)
		}
		req.Header.Set("Accept", "application/json")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Request failed", err), nil
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to read response body", err), nil
		}

		if resp.StatusCode >= 400 {
			return mcp.NewToolResultError(fmt.Sprintf("API error: %s", body)), nil
		}
		// Use properly typed response
		var result models.SubscriptionContract
		if err := json.Unmarshal(body, &result); err != nil {
			// Fallback to raw text if unmarshaling fails
			return mcp.NewToolResultText(string(body)), nil
		}

		prettyJSON, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return mcp.NewToolResultErrorFromErr("Failed to format JSON", err), nil
		}

		return mcp.NewToolResultText(string(prettyJSON)), nil
	}
}

func CreateSubscription_createorupdateTool(cfg *config.APIConfig) models.Tool {
	tool := mcp.NewTool("put_subscriptions_sid",
		mcp.WithDescription("Creates or updates the subscription of specified user to the specified product."),
		mcp.WithString("sid", mcp.Required(), mcp.Description("Subscription entity Identifier. The entity represents the association between a user and a product in API Management.")),
		mcp.WithString("notify", mcp.Description("Notify the subscriber of the subscription state change to Submitted or Active state.")),
		mcp.WithString("api-version", mcp.Required(), mcp.Description("Version of the API to be used with the client request.")),
		mcp.WithString("name", mcp.Description("Input parameter: Subscription name.")),
		mcp.WithString("primaryKey", mcp.Description("Input parameter: Primary subscription key. If not specified during request key will be generated automatically.")),
		mcp.WithString("productId", mcp.Required(), mcp.Description("Input parameter: Product (product id path) for which subscription is being created in form /products/{productId}")),
		mcp.WithString("secondaryKey", mcp.Description("Input parameter: Secondary subscription key. If not specified during request key will be generated automatically.")),
		mcp.WithString("state", mcp.Description("Input parameter: Initial subscription state. If no value is specified, subscription is created with Submitted state. Possible states are * active – the subscription is active, * suspended – the subscription is blocked, and the subscriber cannot call any APIs of the product, * submitted – the subscription request has been made by the developer, but has not yet been approved or rejected, * rejected – the subscription request has been denied by an administrator, * cancelled – the subscription has been cancelled by the developer or administrator, * expired – the subscription reached its expiration date and was deactivated.")),
		mcp.WithString("userId", mcp.Required(), mcp.Description("Input parameter: User (user id path) for whom subscription is being created in form /users/{uid}")),
	)

	return models.Tool{
		Definition: tool,
		Handler:    Subscription_createorupdateHandler(cfg),
	}
}
