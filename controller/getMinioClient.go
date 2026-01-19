package controller

import (
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func GetMinioClient() (*minio.Client, error) {
	endpoint := "de44a35d6e57bfc925824b493b5732f3.r2.cloudflarestorage.com"
	accessKeyID := "f1352e107cec019a11814de61e4fc7a0"
	secretAccessKey := "1c7cffcc176caac50d7d97f19f7d28cfa23a1c183e64272b2fb41d055483a45f"

	return minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKeyID, secretAccessKey, ""),
		Secure: true,
		Region: "auto",
	})
}
