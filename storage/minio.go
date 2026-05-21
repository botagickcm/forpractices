package storage

import (
	"context"
	"fmt"
	"io"
	"log"
	"strings"

	"miniopractice/configs"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type MinioStorage struct {
	Client *minio.Client
	ctx    context.Context
}

func NewMinioStorage() (*MinioStorage, error) {
	cfg := configs.AppConfig

	client, err := minio.New(cfg.MinIOEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.MinIOAccessKey, cfg.MinIOSecretKey, ""),
		Secure: cfg.MinIOUseSSL,
	})

	if err != nil {
		return nil, err
	}
	storage := &MinioStorage{
		Client: client,
		ctx:    context.Background(),
	}
	buckets := []string{cfg.MinIOBucketAttachments, cfg.MinIOBucketTemplates}
	for _, bucket := range buckets {
		exists, _ := client.BucketExists(storage.ctx, bucket)
		if !exists {
			err = client.MakeBucket(storage.ctx, bucket, minio.MakeBucketOptions{})
			if err != nil {
				log.Print("не смогли создать бакет так как Ж :%s", err)
			} else {
				log.Print("получилось создать бакет")
			}
		} else {
			log.Print("такой бакет уже есть")
		}

	}
	return storage, nil
}

func (s *MinioStorage) GetFileURL(objectName string) (string, error) {
	url, err := s.Client.PresignedGetObject(
		s.ctx,
		configs.AppConfig.MinIOBucketAttachments,
		objectName,
		7*24*time.Hour,
		nil,
	)
	if err != nil {
		return "", err
	}
	return url.String(), nil
}
func (s *MinioStorage) SaveTemplate(name, content string) error {
	objectName := fmt.Sprintf("templates/%s.html", name)

	_, err := s.Client.PutObject(
		s.ctx,
		configs.AppConfig.MinIOBucketTemplates,
		objectName,
		strings.NewReader(content),
		int64(len(content)),
		minio.PutObjectOptions{
			ContentType: "text/html",
		},
	)
	return err
}

func (s *MinioStorage) LoadTemplate(name string) (string, error) {
	objectName := fmt.Sprintf("templates/%s.html", name)

	object, err := s.Client.GetObject(
		s.ctx,
		configs.AppConfig.MinIOBucketTemplates,
		objectName,
		minio.GetObjectOptions{},
	)
	if err != nil {
		log.Printf("Ошибка загрузки: %v", err)
		return "", err
	}
	defer object.Close()

	buf := new(strings.Builder)
	_, err = io.Copy(buf, object)
	return buf.String(), err
}
