#!/bin/bash

# Script para escanear o servidor de câmeras específico
# Substitua 'xxxx' pela porta correta se souber

HOST="ycxcctv8.eicp.net"

echo "=== Camera Port Scanner ==="
echo "Escaneando $HOST para portas de câmeras..."
echo ""

# Primeiro, escaneia apenas as portas comuns (mais rápido)
echo "1. Escaneamento rápido (portas comuns de câmeras):"
go run main.go -host=$HOST -common -timeout=3s

echo ""
echo "=================================================="
echo ""

# Se quiser fazer um escaneamento mais amplo, descomente as linhas abaixo:
echo "2. Escaneamento amplo (portas 8000-9999):"
echo "   Isso pode demorar mais..."
go run main.go -host=$HOST -start=8000 -end=9999 -timeout=3s -threads=50

echo ""
echo "Escaneamento concluído!"
echo ""
echo "IMPORTANTE:"
echo "- Para acessar interfaces web: http://$HOST:PORTA/"
echo "- Para streams RTSP: rtsp://$HOST:PORTA/"
echo "- Teste cada porta encontrada individualmente"