package kling

// Task 网关保存的任务, 用于组装官方格式的任务对象
type Task struct {
	Id         string            // 网关任务号
	ExternalId string            // 用户自定义任务号
	Status     string            // 系统标准状态
	Message    string            // 网关自身判定失败时的原因, 上游有返回时以上游为准
	CreatedAt  int64             // 毫秒
	UpdatedAt  int64             // 毫秒
	Upstream   map[string]any    // 最近一次的上游响应, 已去除扣费信息
	Urls       map[string]string // 上游文件地址对应的转存后地址
	ConvUrl    func(url string) string
}

// ConvTask 以上游原始任务为底稿组装官方格式的任务对象, 上游新增的字段会保留;
// 只替换任务号、自定义任务号、状态和文件地址
func ConvTask(task *Task) map[string]any {

	data := make(map[string]any)

	switch upstream := task.Upstream["data"].(type) {
	case map[string]any:
		data = upstream
	case []any:
		if len(upstream) > 0 {
			if first, ok := upstream[0].(map[string]any); ok {
				data = first
			}
		}
	}

	// 扣费信息属于上游账号, 不外露
	for _, key := range []string{"billing", "final_unit_deduction", "final_balance_deduction"} {
		delete(data, key)
	}

	data["id"] = task.Id
	data["status"] = OfficialStatus(task.Status)

	if delete(data, "external_id"); task.ExternalId != "" {
		data["external_id"] = task.ExternalId
	}

	if data["create_time"] == nil {
		data["create_time"] = task.CreatedAt
	}

	if data["update_time"] == nil {
		data["update_time"] = task.UpdatedAt
	}

	if message, _ := data["message"].(string); message == "" && data["status"] == "failed" && task.Message != "" {
		data["message"] = task.Message
	}

	// 文件还没有处理完时不能提前给出结果
	if data["status"] != "succeeded" {
		delete(data, "outputs")
		delete(data, "usage")
		return data
	}

	outputs, _ := data["outputs"].([]any)
	for _, item := range outputs {

		output, ok := item.(map[string]any)
		if !ok {
			continue
		}

		for _, key := range []string{"url", "watermark_url"} {

			url, _ := output[key].(string)
			if url == "" {
				continue
			}

			if stored := task.Urls[url]; stored != "" {
				url = stored
			}

			output[key] = task.ConvUrl(url)
		}
	}

	return data
}

// OfficialStatus 系统标准状态对应的官方状态, 官方没有取消和过期
func OfficialStatus(status string) string {
	switch status {
	case "queued":
		return "submitted"
	case "in_progress":
		return "processing"
	case "completed":
		return "succeeded"
	default:
		return "failed"
	}
}
