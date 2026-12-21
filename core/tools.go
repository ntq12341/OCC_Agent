package main

import (
	"context"
	"encoding/json"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/cloudwego/eino/adk/middlewares/filesystem"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/schema"
)

func getLocalTime() string {
	return time.Now().Format(time.RFC3339)
}

func newTimeTool() tool.InvokableTool {
	info := &schema.ToolInfo{
		Name: "get_local_time",
		Desc: "Lấy giờ hiện tại trên máy khi người dùng hỏi giờ.",
		ParamsOneOf: schema.NewParamsOneOfByParams(
			map[string]*schema.ParameterInfo{},
		),
	}

	return utils.NewTool(info, func(_ context.Context, _ struct{}) (string, error) {
		return getLocalTime(), nil
	})
}

func normalizeFileToolPath(_ context.Context, name, arguments string) (string, error) {
	if runtime.GOOS != "windows" {
		return arguments, nil
	}

	var field string
	switch name {
	case filesystem.ToolNameReadFile, filesystem.ToolNameWriteFile, filesystem.ToolNameEditFile:
		field = "file_path"
	case filesystem.ToolNameLs, filesystem.ToolNameGlob, filesystem.ToolNameGrep:
		field = "path"
	default:
		return arguments, nil
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(arguments), &fields); err != nil {
		return "", err
	}

	rawPath, ok := fields[field]
	if !ok {
		return arguments, nil
	}

	var filePath string
	if err := json.Unmarshal(rawPath, &filePath); err != nil {
		return "", err
	}
	if filepath.IsAbs(filePath) {
		return arguments, nil
	}

	mounted, ok := strings.CutPrefix(path.Clean(strings.ReplaceAll(filePath, "\\", "/")), "/mnt/")
	if !ok {
		return arguments, nil
	}
	drive, rest, _ := strings.Cut(mounted, "/")
	if len(drive) != 1 {
		return arguments, nil
	}
	drive = strings.ToUpper(drive)
	if drive[0] < 'A' || drive[0] > 'Z' {
		return arguments, nil
	}

	nativePath, err := json.Marshal(filepath.FromSlash(drive + ":/" + rest))
	if err != nil {
		return "", err
	}
	fields[field] = nativePath
	normalized, err := json.Marshal(fields)
	return string(normalized), err
}
