package elevenlabs

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"slices"

	"github.com/iimeta/fastapi-sdk/v2/util"
)

// 官方原生请求, 请求体原样转发
type Request struct {
	Method      string
	Path        string // 以 /v1 或 /v2 开头的官方路径
	RawQuery    string
	ContentType string
	Body        []byte
	Form        *multipart.Form // 不为空时以 multipart/form-data 发送, 忽略 ContentType 和 Body
}

// 发起原生请求, 成功时返回原始响应, 由调用方读取并关闭响应体; 上游返回错误状态码时返回 *Error
func (e *ElevenLabs) Do(ctx context.Context, request *Request) (*http.Response, error) {

	var (
		contentType = request.ContentType
		body        io.Reader
		length      int64
	)

	if request.Form != nil {

		form, err := newFormBody(request.Form)
		if err != nil {
			return nil, err
		}

		defer form.Close()

		body, length, contentType = form, form.length, form.contentType

	} else if len(request.Body) > 0 {
		body, length = bytes.NewReader(request.Body), int64(len(request.Body))
	}

	rawURL := e.baseUrl() + request.Path
	if request.RawQuery != "" {
		rawURL += "?" + request.RawQuery
	}

	response, err := util.HttpRaw(ctx, request.Method, rawURL, e.requestHeader(contentType), body, length, e.Timeout, e.ProxyUrl)
	if err != nil {
		return nil, err
	}

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		defer response.Body.Close()
		return nil, newResponseError(response, e.Key)
	}

	return response, nil
}

// 从已上传的表单重新组装请求体, 文件边读边发, 不整体读入内存
type formBody struct {
	io.Reader
	files       []multipart.File
	length      int64
	contentType string
}

func newFormBody(form *multipart.Form) (body *formBody, err error) {

	var (
		buf     bytes.Buffer
		writer  = multipart.NewWriter(&buf)
		readers []io.Reader
	)

	body = &formBody{contentType: writer.FormDataContentType()}

	defer func() {
		if err != nil {
			_ = body.Close()
		}
	}()

	flush := func() {
		body.length += int64(buf.Len())
		readers = append(readers, bytes.NewReader(bytes.Clone(buf.Bytes())))
		buf.Reset()
	}

	for _, name := range sortedKeys(form.Value) {
		for _, value := range form.Value[name] {

			// 与官方 SDK 一致, 此字段以 JSON 分段发送
			if name == "additional_formats" {

				var part io.Writer
				if part, err = writer.CreatePart(textproto.MIMEHeader{
					"Content-Disposition": {`form-data; name="additional_formats"`},
					"Content-Type":        {"application/json"},
				}); err != nil {
					return body, err
				}

				if _, err = io.WriteString(part, value); err != nil {
					return body, err
				}

				continue
			}

			if err = writer.WriteField(name, value); err != nil {
				return body, err
			}
		}
	}

	for _, name := range sortedKeys(form.File) {
		for _, header := range form.File[name] {

			// 沿用客户端的分段头, 保留文件名和类型
			if _, err = writer.CreatePart(header.Header); err != nil {
				return body, err
			}

			flush()

			file, err := header.Open()
			if err != nil {
				return body, err
			}

			body.files = append(body.files, file)
			body.length += header.Size
			readers = append(readers, file)
		}
	}

	if err = writer.Close(); err != nil {
		return body, err
	}

	flush()

	body.Reader = io.MultiReader(readers...)

	return body, nil
}

func (b *formBody) Close() (err error) {
	for _, file := range b.files {
		if e := file.Close(); e != nil {
			err = e
		}
	}
	return err
}

func sortedKeys[T any](m map[string]T) []string {

	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}

	slices.Sort(keys)

	return keys
}
