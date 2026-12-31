package responses

import "github.com/zdunecki/openresponses-go/v3/v3/packages/param"

// ToolParamOfFunctionWithDescription creates a function tool with an explicit
// description. Use ToolParamOfFunction to omit the description.
func ToolParamOfFunctionWithDescription(name, description string, parameters map[string]any, strict bool) ToolUnionParam {
	tool := ToolParamOfFunction(name, parameters, strict)
	tool.OfFunction.Description = param.NewOpt(description)
	return tool
}
