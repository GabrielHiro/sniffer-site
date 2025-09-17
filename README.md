# Camera Port Scanner

Um scanner de portas em Go especificamente projetado para encontrar interfaces de câmeras IP e sistemas de vigilância.

## Funcionalidades

- Scanner de portas TCP multi-threaded
- Detecção automática de serviços de câmeras
- Verificação de banners para identificação de serviços
- Modo de escaneamento rápido para portas comuns de câmeras
- Sugestões automáticas de URLs de acesso

## Portas Comuns de Câmeras Suportadas

- **80, 8000-8999, 9000-9999**: Interfaces web HTTP
- **443**: Interface web HTTPS
- **554**: RTSP (Real Time Streaming Protocol)
- **1935**: RTMP (Real Time Messaging Protocol)
- **5000**: UPnP (Descoberta automática)
- **34567, 37777**: Dahua DVR/NVR
- **2000**: Cisco SCCP

## Instalação

```bash
git clone <repository>
cd camera-port-scanner
go mod tidy
```

## Uso

### Compilar o programa
```bash
go build -o scanner main.go
```

### Escaneamento rápido (portas comuns de câmeras)
```bash
# Para o seu caso específico:
go run main.go -host=ycxcctv8.eicp.net -common

# Ou compilado:
./scanner -host=ycxcctv8.eicp.net -common
```

### Escaneamento completo de um range
```bash
go run main.go -host=ycxcctv8.eicp.net -start=8000 -end=9000
```

### Escaneamento com configurações personalizadas
```bash
go run main.go -host=ycxcctv8.eicp.net -start=1 -end=65535 -threads=200 -timeout=3s
```

## Opções de Linha de Comando

- `-host`: Host ou IP alvo (obrigatório)
- `-common`: Escanear apenas portas comuns de câmeras (recomendado)
- `-start`: Porta inicial (padrão: 1)
- `-end`: Porta final (padrão: 65535)
- `-timeout`: Timeout para conexão (padrão: 2s)
- `-threads`: Número de threads (padrão: 100)
- `-help`: Mostrar ajuda

## Exemplo de Saída

```
Escaneando portas comuns de câmeras em ycxcctv8.eicp.net
Portas a verificar: [80 443 554 8000 8080 8081 ...]
Timeout: 2s

[+] Porta 80 ABERTA - Serviço: HTTP (Provável interface web de câmera)
[+] Porta 8080 ABERTA - Serviço: HTTP (Interface alternativa)
    Banner: HTTP/1.1 200 OK...
[+] Porta 554 ABERTA - Serviço: RTSP (Stream de vídeo)

=== RESUMO DOS RESULTADOS ===
Portas abertas encontradas: 3

Porta 80 - HTTP (Provável interface web de câmera)
  Acesso: http://ycxcctv8.eicp.net:80/

Porta 8080 - HTTP (Interface alternativa)
  Banner: HTTP/1.1 200 OK...
  Acesso: http://ycxcctv8.eicp.net:8080/

Porta 554 - RTSP (Stream de vídeo)
  Stream RTSP: rtsp://ycxcctv8.eicp.net:554/
```

## Dicas de Uso

1. **Sempre comece com `-common`** para escaneamento rápido
2. **Use timeouts maiores** para conexões lentas: `-timeout=5s`
3. **Ajuste o número de threads** conforme sua conexão: `-threads=50` para conexões mais lentas
4. **Para ranges grandes**, use menos threads para evitar sobrecarga

## Testando Câmeras Encontradas

Após encontrar portas abertas:

1. **Interfaces Web (80, 8xxx, 9xxx)**: Acesse via navegador
2. **RTSP (554)**: Use VLC ou similar com URL `rtsp://host:554/`
3. **HTTPS (443)**: Acesse via `https://host:443/`

## Aviso Legal

Este scanner deve ser usado apenas em sistemas de sua propriedade ou com autorização explícita. O uso não autorizado pode violar leis locais.