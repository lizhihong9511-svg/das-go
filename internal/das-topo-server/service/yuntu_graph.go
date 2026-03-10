package service

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"io"
	"mime/multipart"
	"net/http"
	"time"
)

// 构造请求参数
type usfConvertRequest struct {
	Compress         bool   `json:"compress"`
	GzipAndBase64Usf string `json:"gzipAndBase64Usf"`
	ReturnCim        bool   `json:"returnCim"`
	ReturnSvg        bool   `json:"returnSvg"`
}
type usfConvertData struct {
	CimStr string `json:"cimStr"`
	SvgStr string `json:"svgStr"`
}

func callUSFConvertAPI(reqBody *usfConvertRequest) (*usfConvertData, error) {
	// 序列化为 JSON
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	// 创建 HTTP 请求
	req, err := http.NewRequest("POST", "http://192.168.52.184:30110/graphicsserver/cimTrans/v2/generateCim", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("tenantcode", "hb")
	// 发送请求
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// 读取响应
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	// USFConvertResponse 外部响应结构
	respStruct := struct {
		Code     int            `json:"code"`
		Data     usfConvertData `json:"data"`
		DateTime string         `json:"dateTime"`
		DevMsg   string         `json:"devMsg"`
		Msg      string         `json:"msg"`
		Success  bool           `json:"success"`
	}{}

	if err := json.Unmarshal(body, &respStruct); err != nil {
		return nil, err
	}
	if respStruct.Code != 200 {
		return nil, errors.New(respStruct.Msg)
	}
	return &respStruct.Data, nil
}

func createMultipartFile(prefix, suffix, fileContent string) (*multipart.FileHeader, error) {
	fileName := prefix + suffix
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", fileName)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	part.Write([]byte(fileContent))
	writer.Close() //切记关闭

	req, _ := http.NewRequest("POST", "", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	_, fh, err := req.FormFile("file")
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return fh, nil
}
func decodeBase64AndUnzip(encodedString string) (string, error) {
	// Base64解码
	decodedBytes, err := base64.StdEncoding.DecodeString(encodedString)
	if err != nil {
		return "", err
	}
	// Gzip解压
	reader, err := gzip.NewReader(bytes.NewReader(decodedBytes))
	if err != nil {
		return "", err
	}
	defer reader.Close()
	data, err := io.ReadAll(reader)
	if err != nil {
		return "", err
	}

	return string(data), nil
}
func compressAndEncodeFile(file *multipart.FileHeader) (string, error) {
	// 打开文件
	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	// 读取文件内容
	data, err := io.ReadAll(src)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer

	// Gzip压缩
	gzipWriter := gzip.NewWriter(&buf)
	if _, err := gzipWriter.Write(data); err != nil {
		return "", err
	}
	if err := gzipWriter.Close(); err != nil {
		return "", err
	}
	// Base64编码
	return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}
