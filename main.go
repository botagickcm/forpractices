package main

import (
	"context"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func uploadTestFile(client *minio.Client, ctx context.Context, bucketName string) {

	filePath := "uploads/test.txt"
	content := "salem from minio"

	err := os.WriteFile(filePath, []byte(content), 0644)
	if err != nil {
		log.Printf("Ошибка создания тестового файла: %v", err)
		return
	}
	objectName := "test/test.txt"
	contentType := "text/plain"

	info, err := client.FPutObject(ctx, bucketName, objectName, filePath, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		log.Fatalf("Ошибка загрузки файла: %v", err)
	}

	log.Printf("📤 Файл '%s' успешно загружен (размер: %d байт)\n", objectName, info.Size)

}
func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Ошибка загрузки")
	}
	endpoint := os.Getenv("MINIO_ENDPOINT")
	accessKeyID := os.Getenv("MINIO_ACCESS_KEY")
	secretAccessKey := os.Getenv("MINIO_SECRET_KEY")
	useSSL := os.Getenv("MINIO_USE_SSL") == "true"
	ctx := context.Background()
	minioClient, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKeyID, secretAccessKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		log.Fatal("не смогли подкл к минио %v", err)
	}
	bucketName := os.Getenv("MINIO_BUCKET_NAME")
	location := "us-east-1"
	err = minioClient.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{Region: location})
	if err != nil {
		exist, errBucketExist := minioClient.BucketExists(ctx, bucketName)
		if errBucketExist != nil && exist {
			log.Printf("Бакет %s уже существует ", bucketName)
		} else {
			log.Printf("ошибка при созданни бакета", err)

		}

	} else {
		log.Printf("Бакет создан успешно %s", bucketName)
	}
	uploadTestFile(minioClient, ctx, bucketName)

}
