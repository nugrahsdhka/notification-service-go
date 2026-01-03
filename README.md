# 📨 Notification Microservice (Go Consumer)

> **High-Performance Worker Service** built with **Golang** to handle background tasks and email notifications via **RabbitMQ**.

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge\&logo=go\&logoColor=white)
![RabbitMQ](https://img.shields.io/badge/RabbitMQ-FF6600?style=for-the-badge\&logo=rabbitmq\&logoColor=white)
![Microservices](https://img.shields.io/badge/Architecture-Microservices-blueviolet?style=for-the-badge)

---

## 📖 About the Project

This repository contains the **Notification Worker Service** for a **Job Portal Microservices Architecture**.

While the **Main API (Node.js + TypeScript)** handles HTTP requests and user-facing operations, this **Go-based service** runs asynchronously in the background to process heavy tasks—specifically **sending email notifications**.

By offloading these tasks to a separate service, the main API remains **fast, responsive, and scalable**.

**Service Role:** Consumer (Listen & Process)
**Trigger Event:** A user applies for a job
**Responsibility:** Consume messages from RabbitMQ and send notification emails

---

## 🏗️ Architecture Overview

This service acts as a **RabbitMQ consumer**, listening for events published by the Node.js API.

```mermaid
sequenceDiagram
    participant User
    participant NodeAPI as 🟢 Node.js API (Producer)
    participant RabbitMQ as 🟠 RabbitMQ (Queue)
    participant GoService as 🔵 Go Service (Consumer)
    participant Email as 📧 Mailtrap (SMTP)

    User->>NodeAPI: POST /apply (User Applies)
    NodeAPI->>User: 201 Created (Instant Response)
    Note right of NodeAPI: Async Process
    NodeAPI->>RabbitMQ: Publish Message ("New Applicant")
    
    loop Background Process
        GoService->>RabbitMQ: Listen for Messages
        RabbitMQ->>GoService: Deliver Message
        GoService->>Email: Send Email via SMTP
    end
```

---

## 🛠️ Tech Stack

* **Language:** Golang (v1.23+)
* **Message Broker:** RabbitMQ (CloudAMQP compatible)
* **Protocol:** AMQP 0-9-1

### Libraries

* `github.com/rabbitmq/amqp091-go` — RabbitMQ client
* `github.com/joho/godotenv` — Environment variable management

### Email

* **Mailtrap SMTP** (recommended for development & testing)

---

## 🚀 Getting Started

### Prerequisites

* Go installed (**v1.18+**)
* RabbitMQ instance (Local or CloudAMQP)
* SMTP credentials (Mailtrap recommended)

---

### 1️⃣ Clone the Repository

```bash
git clone https://github.com/YOUR_USERNAME/notification-service-go.git
cd notification-service-go
```

---

### 2️⃣ Setup Environment Variables

Create a `.env` file in the project root:

```env
# RabbitMQ Connection String
AMQP_URL="amqps://user:pass@host/vhost"

# SMTP Configuration (Mailtrap)
SMTP_HOST="sandbox.smtp.mailtrap.io"
SMTP_PORT="2525"
SMTP_USER="your_mailtrap_user"
SMTP_PASS="your_mailtrap_password"
```

---

### 3️⃣ Install Dependencies

```bash
go mod tidy
```

---

### 4️⃣ Run the Service

```bash
go run main.go
```

Expected output:

```text
🚀 Notification Service Berjalan...
📬 Menunggu pesan untuk kirim email...
```

---

## 🧪 How to Test (Integration Flow)

To test the full microservice flow:

1. Start this Go notification service.
2. Start the **Job Portal Main API (Node.js)**.
3. Trigger an action:

   * Send a request to `POST /api/jobs/:id/apply` via Postman or REST client.

### Expected Behavior

* ✅ Node.js API responds immediately (non-blocking)

* ✅ Go service logs incoming messages:

  ```text
  📩 DITERIMA: User ID X applied...
  ```

* ✅ Email appears in the Mailtrap inbox

---

## 🔗 Related Repository

This service is designed to work alongside the main Job Portal backend:

👉 **[Job Portal Main API (Node.js + TypeScript)](https://github.com/nugrahsdhka/job-portal-api)**

---

## 📌 Notes

* This service is **stateless** and can be horizontally scaled.
* Designed as a **pure worker/consumer**, no HTTP server required.
* Ideal for handling:

  * Email notifications
  * Background jobs
  * Event-driven workflows

---

## 📄 License

MIT License
