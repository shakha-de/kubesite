# 🚀 KubeCite: A Kubernetes-Ready Go Storefront

**KubeCite** is a lightweight, modern web application built with **Go 1.26** and **Alpine Linux**. It serves as both a high-performance storefront demonstration and a diagnostic tool for Kubernetes practitioners. 

With its built-in real-time server diagnostic panel, KubeCite is specifically engineered to test and demonstrate **Load Balancing**, **Horizontal Pod Autoscaling (HPA)**, and **Ingress Controller** configurations in a containerized environment.

---

## ✨ Features

-   **⚡ High-Performance Go Backend**: Leveraged Go's native `html/template` package for fast, server-side rendering.
-   **🛠️ Real-Time Diagnostics Panel**: A non-intrusive UI overlay that displays:
    -   **Hostname / Pod ID**: Quickly verify which pod is serving your request.
    -   **Node Name & Pod IP**: Transparent infrastructure tracking via environment variables.
    -   **Server Uptime**: Real-time counter of the pod’s operational duration.
    -   **Runtime Environment**: Displays Go version, OS, and Architecture.
-   **🎨 Premium UI Design**: A minimalist, high-conversion "KubeCite" storefront with a built-in dark mode diagnostic panel.
-   **📦 Minimalist Containerization**: Multi-stage build process resulting in an ultra-small Docker image (approx. 10MB).

---

## 🏗️ Getting Started

### Prerequisites

-   **Go 1.26+** (for local development)
-   **Docker** (for containerized deployment)

### Running Locally (Go)

```bash
# Clone the repository
git clone https://github.com/shakhade/kube-site.git
cd kube-site

# Run the application
go run main.go
```
The server will be available at `http://localhost:8080`.

### Running with Docker

Pull and run the pre-built image from Docker Hub:

```bash
docker pull shakhade/kube-site:latest
docker run -p 8080:8080 shakhade/kube-site:latest
```

### Build Your Own Image

```bash
docker build -t your-username/kube-site:latest .
```

---

## ☸️ Kubernetes Deployment

KubeCite is designed to integrate seamlessly with the Kubernetes Downward API. You can pass node and pod information directly to the UI using environment variables:

-   `PORT`: Port the server listens on (default: `8080`).
-   `NODE_NAME`: The name of the node where the pod is scheduled.
-   `POD_IP`: The internal IP address of the pod.

### Example Deployment Snippet

```yaml
env:
  - name: NODE_NAME
    valueFrom:
      fieldRef:
        fieldPath: spec.nodeName
  - name: POD_IP
    valueFrom:
      fieldRef:
        fieldPath: status.podIP
```

---

## 🛠️ Tech Stack

-   **Language**: [Go (Golang)](https://golang.org/)
-   **Frontend**: HTML5, Vanilla CSS3 (Custom Design System)
-   **Containerization**: Docker (Alpine Multi-Stage Build)
-   **Icons/Images**: Dynamic SVG Generation

---

## 📄 License

This project is open-source and available under the **MIT License**.

Developed with 💙 for the Kubernetes community.
