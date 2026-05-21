package main

import (
	"log"
	"miniopractice/configs"
	"miniopractice/email"
	"miniopractice/storage"

	"time"
)

func main() {
	configs.LoadConfig()
	minioStorage, err := storage.NewMinioStorage()
	if err != nil {
		log.Fatal("Ошибка с MinIO ", err)
	}
	sender := email.NewEmailSender(minioStorage)
	templateContent := `
	<html>
	<body>
		<h1>Привет, {{Name}}!</h1>
		<p>{{Message}}</p>
		<p>Время: {{Time}}</p>
	</body>
	</html>
	`
	err = minioStorage.SaveTemplate("welcome", templateContent)
	if err != nil {
		log.Print("ошибка связанная с шаблоном", err)
	}
	data := map[string]string{
		"Name":    "Bota",
		"Message": "Everything works well",
		"Time":    time.Now().Format("15:04:05"),
	}
	err = sender.SendWithTemplate("akbota.bolat678@gmail.com", "message from minio", "welcome", data)
	if err != nil {
		log.Fatal("хмм не отправляется ошибка", err)
	}
	err = sender.SendSimple("akbota.bolat678@gmail.com",
		"another message",
		"checking simple message")

	err = sender.SendHTML("akbota.bolat678@gmail.com", "message from minio simple messaging", "welcome")
	if err != nil {
		log.Fatal("хмм не отправляется ошибка", err)
	}

}
