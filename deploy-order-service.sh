#!/bin/bash

# Цвета для вывода
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Функции для вывода
print_step() { echo -e "${BLUE}▶${NC} $1"; }
print_success() { echo -e "${GREEN}✓${NC} $1"; }
print_error() { echo -e "${RED}✗${NC} $1"; }
print_info() { echo -e "${YELLOW}ℹ${NC} $1"; }

echo "==========================================="
echo "🚀 ORDER-SERVICE DEPLOYMENT TO MARKET NAMESPACE"
echo "==========================================="

# 1. Проверка Minikube
print_step "Checking Minikube status..."
if ! minikube status | grep -q "Running"; then
    print_error "Minikube is not running. Starting Minikube..."
    minikube start --cpus=2 --memory=4096
    if [ $? -ne 0 ]; then
        print_error "Failed to start Minikube"
        exit 1
    fi
fi
print_success "Minikube is running"

# 2. Настройка Docker для Minikube
print_step "Configuring Docker for Minikube..."
eval $(minikube docker-env)
if [ $? -ne 0 ]; then
    print_error "Failed to configure Docker"
    exit 1
fi
print_success "Docker configured for Minikube"

# 3. Сборка Docker образа
print_step "Building Docker image..."
if docker build -t order-service:latest .; then
    print_success "Image built successfully: order-service:latest"
else
    print_error "Docker build failed"
    exit 1
fi

# 4. Проверка namespace market
print_step "Checking namespace market..."
if ! kubectl get namespace market >/dev/null 2>&1; then
    print_error "Namespace 'market' not found"
    echo "Available namespaces:"
    kubectl get namespaces
    exit 1
fi
print_success "Namespace 'market' exists"

# 5. Проверка зависимых сервисов в market namespace
print_step "Checking dependencies in market namespace..."
print_info "Required services in market:"
echo "  • users-service (port 8073)"
echo "  • reserv-service (port 8074)"
echo "  • weapon-service (port 8076)"
echo "  • armor-service (port 8077)"
echo ""

# Проверяем существующие сервисы
SERVICES_IN_MARKET=$(kubectl get services -n market --no-headers 2>/dev/null | awk '{print $1}')

REQUIRED_SERVICES=("users-service" "reserv-service" "weapon-service" "armor-service")
MISSING_SERVICES=()

for svc in "${REQUIRED_SERVICES[@]}"; do
    if echo "$SERVICES_IN_MARKET" | grep -q "^$svc$"; then
        print_success "✓ $svc found in market namespace"
    else
        print_error "✗ $svc NOT found in market namespace"
        MISSING_SERVICES+=("$svc")
    fi
done

if [ ${#MISSING_SERVICES[@]} -gt 0 ]; then
    print_info "Missing services: ${MISSING_SERVICES[*]}"
    print_info "Some features may not work properly."
    read -p "Continue anyway? (y/n): " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        exit 1
    fi
fi

# 6. Удаляем старые deployments order-service в namespace market
print_step "Cleaning up OLD order-service deployments in market namespace..."
ORDER_DEPLOYMENTS=$(kubectl get deployments -n market --no-headers 2>/dev/null | awk '{print $1}' | grep "^order-service")

if [ -n "$ORDER_DEPLOYMENTS" ]; then
    echo "Found old order-service deployments to delete:"
    for DEPLOY in $ORDER_DEPLOYMENTS; do
        echo "  - $DEPLOY"
        kubectl delete deployment -n market "$DEPLOY" --ignore-not-found
    done
    print_success "Old deployments deleted"
    
    # Ждем удаления подов
    print_info "Waiting for old pods to terminate..."
    sleep 5
    
    # Форсированное удаление старых подов
    kubectl delete pods -n market -l app=order-service --ignore-not-found --force --grace-period=0 2>/dev/null
    sleep 2
else
    print_success "No old order-service deployments found"
fi

# 7. Создаём новый deployment в namespace market
TIMESTAMP=$(date +%Y%m%d%H%M%S)
NEW_DEPLOYMENT_NAME="order-service-v${TIMESTAMP}"

print_step "Creating NEW deployment in market namespace: ${NEW_DEPLOYMENT_NAME}..."
cat <<YAML | kubectl apply -n market -f -
apiVersion: apps/v1
kind: Deployment
metadata:
  name: ${NEW_DEPLOYMENT_NAME}
  namespace: market
spec:
  replicas: 1
  selector:
    matchLabels:
      app: order-service
      version: "v${TIMESTAMP}"
  template:
    metadata:
      labels:
        app: order-service
        version: "v${TIMESTAMP}"
    spec:
      containers:
      - name: order-service
        image: order-service:latest
        imagePullPolicy: Never
        ports:
        - containerPort: 8075
        env:
        # Конфигурация внешних сервисов
        - name: USERS_SERVICE_URL
          value: "http://users-service:8073"
        - name: RESERV_SERVICE_URL
          value: "http://reserv-service:8074"
        - name: MARKET_SERVICE_URL
          value: "http://market-service:8070"
        # Настройки приложения
        - name: APP_PORT
          value: "8075"
        - name: LOG_LEVEL
          value: "info"
        - name: GIN_MODE
          value: "release"
        resources:
          requests:
            memory: "128Mi"
            cpu: "100m"
          limits:
            memory: "256Mi"
            cpu: "150m"
        readinessProbe:
          httpGet:
            path: /order/health
            port: 8075
          initialDelaySeconds: 15
          periodSeconds: 10
          timeoutSeconds: 3
        livenessProbe:
          httpGet:
            path: /order/health
            port: 8075
          initialDelaySeconds: 30
          periodSeconds: 20
        startupProbe:
          httpGet:
            path: /order/health
            port: 8075
          failureThreshold: 30
          periodSeconds: 5
YAML
print_success "Deployment ${NEW_DEPLOYMENT_NAME} created in market namespace"

# 8. Service в namespace market (создаем или обновляем)
print_step "Creating/Updating service in market namespace..."
cat <<YAML | kubectl apply -n market -f -
apiVersion: v1
kind: Service
metadata:
  name: order-service
  namespace: market
spec:
  selector:
    app: order-service
    version: "v${TIMESTAMP}"
  ports:
  - port: 8075
    targetPort: 8075
    protocol: TCP
  type: ClusterIP
YAML
print_success "Service order-service ready in market namespace"

# 9. Ждём запуска новой поды
print_step "Waiting for NEW pod in market namespace..."
MAX_WAIT=120
POD_READY=false
for i in $(seq 1 $MAX_WAIT); do
    POD_NAME=$(kubectl get pods -n market -l version=v${TIMESTAMP} -o jsonpath='{.items[0].metadata.name}' 2>/dev/null)
    
    if [ -n "$POD_NAME" ]; then
        POD_STATUS=$(kubectl get pod -n market "$POD_NAME" -o jsonpath='{.status.phase}' 2>/dev/null)
        POD_READY_STATE=$(kubectl get pod -n market "$POD_NAME" -o jsonpath='{.status.containerStatuses[0].ready}' 2>/dev/null)
        
        if [[ "$POD_STATUS" == "Running" ]] && [[ "$POD_READY_STATE" == "true" ]]; then
            print_success "✅ New pod $POD_NAME is running and ready!"
            POD_READY=true
            break
        fi
    fi
    
    if [ $i -eq $MAX_WAIT ]; then
        print_error "❌ Timeout waiting for pod"
        echo "Current pods in market namespace:"
        kubectl get pods -n market
        echo ""
        echo "Checking deployment status:"
        kubectl describe deployment -n market ${NEW_DEPLOYMENT_NAME} | tail -30
        echo ""
        echo "Pod logs:"
        if [ -n "$POD_NAME" ]; then
            kubectl logs -n market $POD_NAME --tail=20
        fi
        exit 1
    fi
    
    if [ $((i % 10)) -eq 0 ]; then
        echo -n "${i}s"
    else
        echo -n "."
    fi
    sleep 1
done
echo ""

# 10. Проверка статуса
print_step "Checking status in market namespace..."
echo ""
echo "📊 CURRENT PODS IN MARKET:"
kubectl get pods -n market -o wide | grep -E "(NAME|order-service)"
echo ""
echo "📊 CURRENT DEPLOYMENTS IN MARKET:"
kubectl get deployments -n market | grep -E "(NAME|order-service)"
echo ""
echo "📊 SERVICES IN MARKET:"
kubectl get services -n market | grep -E "(NAME|order-service)"

# 11. Тестирование приложения
print_step "Testing application..."
# Запускаем port-forward в фоне
kubectl port-forward -n market svc/order-service 8075:8075 > /dev/null 2>&1 &
PF_PID=$!
sleep 8  # Даем больше времени для запуска

echo "Testing health endpoint..."
if curl -s --max-time 15 http://localhost:8075/health > /dev/null 2>&1; then
    print_success "✅ App is responding!"
    echo ""
    echo "   Health check response:"
    curl -s http://localhost:8075/order/health | jq . 2>/dev/null || curl -s http://localhost:8075/order/health
    echo ""
    
    # Тестируем зависимые сервисы через логи
    print_step "Checking service dependencies..."
    echo "   Checking service logs for connection status..."
    kubectl logs -n market -l version=v${TIMESTAMP} --tail=10 | grep -i "connect\|error\|fail\|user\|weapon\|armor" || true
else
    print_error "❌ App not responding on health endpoint"
    echo ""
    echo "Checking logs..."
    kubectl logs -n market -l version=v${TIMESTAMP} --tail=30
    echo ""
    echo "Checking pod events..."
    POD_NAME=$(kubectl get pods -n market -l version=v${TIMESTAMP} -o jsonpath='{.items[0].metadata.name}' 2>/dev/null)
    if [ -n "$POD_NAME" ]; then
        kubectl describe pod -n market $POD_NAME | grep -A 10 "Events:"
    fi
fi

# Убиваем port-forward
kill $PF_PID 2>/dev/null

# 12. Очистка других deployment order-service (кроме текущего)
print_step "Final cleanup of other order-service deployments in market..."
OTHER_DEPLOYMENTS=$(kubectl get deployments -n market --no-headers 2>/dev/null | awk '{print $1}' | grep "^order-service" | grep -v "^${NEW_DEPLOYMENT_NAME}$")

if [ -n "$OTHER_DEPLOYMENTS" ]; then
    echo "Found other order-service deployments to clean up:"
    for DEPLOY in $OTHER_DEPLOYMENTS; do
        echo "  - $DEPLOY"
        kubectl delete deployment -n market "$DEPLOY" --ignore-not-found
    done
    print_success "Other order-service deployments cleaned"
else
    print_success "No other order-service deployments found"
fi

# 13. Создаем ConfigMap для внешних URL (опционально)
print_step "Creating ConfigMap for external URLs..."
cat <<YAML | kubectl apply -n market -f -
apiVersion: v1
kind: ConfigMap
metadata:
  name: order-service-config
  namespace: market
data:
  users-service-url: "http://users-service:8073"
  reserv-service-url: "http://reserv-service:8074"
  market-service-url: "http://market-service:8070"
  app-port: "8075"
YAML
print_success "ConfigMap created"

echo ""
echo "==========================================="
echo "✅ ORDER-SERVICE DEPLOYMENT COMPLETE!"
echo "==========================================="
echo ""
echo "📌 Summary:"
echo "   • Namespace: market"
echo "   • New Deployment: ${NEW_DEPLOYMENT_NAME}"
echo "   • Version: v${TIMESTAMP}"
echo "   • Image: order-service:latest"
echo "   • Service: order-service:8075"
echo "   • Health: /health"
echo "   • Dependencies:"
echo "       - users-service:8073"
echo "       - reserv-service:8074"
echo "       - market-service:8070"
echo ""
echo "🌐 Access from Postman:"
echo "   Method 1 (Port-forward):"
echo "     1. kubectl port-forward -n market svc/order-service 8075:8075"
echo "     2. Use: http://localhost:8075/health"
echo "     3. Create order: POST http://localhost:8075/orders/{email}/{item}"
echo ""
echo "   Method 2 (Minikube IP):"
echo "     1. minikube service -n market order-service --url"
echo ""
echo "📊 Commands to check resources:"
echo "   kubectl get pods -n market -l app=order-service"
echo "   kubectl get deployments -n market -l app=order-service"
echo "   kubectl get services -n market -l app=order-service"
echo "   kubectl logs -n market -l app=order-service --tail=20"
echo "   kubectl describe pod -n market -l app=order-service"
echo ""
echo "🔄 To update/rollback:"
echo "   Run this script again!"
echo ""
echo "🔧 Troubleshooting:"
echo "   If external services are not reachable:"
echo "   1. Check if services exist: kubectl get services -n market"
echo "   2. Check DNS resolution: kubectl exec -n market -it \$(kubectl get pod -n market -l app=order-service -o jsonpath='{.items[0].metadata.name}') -- nslookup users-service"
echo "   3. Check network connectivity: kubectl exec -n market -it \$(kubectl get pod -n market -l app=order-service -o jsonpath='{.items[0].metadata.name}') -- curl -v http://users-service:8073/health"
echo ""
echo "📝 Example API calls:"
echo "   Create order for user with email and item:"
echo "   curl -X POST http://localhost:8075/orders/sasha_knyazev_2016@bk.ru/Стальной\ меч"
echo ""