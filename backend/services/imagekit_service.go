package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"

	"github.com/wira/photo-gallery/backend/config"
)

type ImageKitResponse struct {
	FileID string `json:"fileId"`
	Name   string `json:"name"`
	URL    string `json:"url"`
}

func UploadImage(file multipart.File, header *multipart.FileHeader) (*ImageKitResponse, error) {
	var requestBody bytes.Buffer

	writer := multipart.NewWriter(&requestBody)

	part, err := writer.CreateFormFile("file", header.Filename)
	if err != nil {
		return nil, err
	}

	_, err = io.Copy(part, file)
	if err != nil {
		return nil, err
	}

	writer.WriteField("fileName", header.Filename)

	err = writer.Close()
	if err != nil {
		return nil, err
	}

	url := "https://upload.imagekit.io/api/v1/files/upload"

	req, err := http.NewRequest(
		http.MethodPost,
		url,
		&requestBody,
	)
	if err != nil {
		return nil, err
	}

	req.SetBasicAuth(config.ImageKit.PrivateKey, "")
	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ImageKit upload failed: %s", string(body))
	}

	var result ImageKitResponse

	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func DeleteImage(fileID string) error {
	endpoint := "https://api.imagekit.io/v1/files/" + url.PathEscape(fileID)

	req, err := http.NewRequest(http.MethodDelete, endpoint, nil)
	if err != nil {
		return err
	}

	req.SetBasicAuth(config.ImageKit.PrivateKey, "")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf(
			"failed to delete imagekit file: status %d, %s",
			resp.StatusCode,
			string(body),
		)
	}

	return nil
}
