# Como Interpretar os Resultados do Scanner

## Exemplo de Execução

```bash
./camera-scanner -host=ycxcctv8.eicp.net -common
```

## Tipos de Resultados Esperados

### 1. Portas HTTP Encontradas (80, 8xxx, 9xxx)
```
[+] Porta 8080 ABERTA - Serviço: HTTP (Interface alternativa)
    Banner: HTTP/1.1 200 OK...
    Acesso: http://ycxcctv8.eicp.net:8080/
```
**O que fazer:**
- Abra no navegador: `http://ycxcctv8.eicp.net:8080/`
- Teste URLs comuns: `/admin`, `/web`, `/login`
- Procure por login de câmera

### 2. Porta RTSP Encontrada (554)
```
[+] Porta 554 ABERTA - Serviço: RTSP (Stream de vídeo)
    Stream RTSP: rtsp://ycxcctv8.eicp.net:554/
```
**O que fazer:**
- Abra no VLC: Media → Open Network Stream
- URL: `rtsp://ycxcctv8.eicp.net:554/`
- Teste caminhos: `/stream1`, `/live`, `/cam1`

### 3. Porta HTTPS Encontrada (443)
```
[+] Porta 443 ABERTA - Serviço: HTTPS (Interface web segura)
    Acesso: https://ycxcctv8.eicp.net:443/
```
**O que fazer:**
- Acesse via HTTPS (pode dar aviso de certificado)
- Mesmas URLs que HTTP

### 4. Portas de DVR Encontradas (37777, 34567)
```
[+] Porta 37777 ABERTA - Serviço: Dahua DVR/NVR
```
**O que fazer:**
- Use software específico (SmartPSS, ISS7000)
- Ou tente via HTTP: `http://ycxcctv8.eicp.net:37777/`

## URLs Comuns para Testar

Quando encontrar uma porta HTTP, teste estas URLs:
- `http://host:porta/`
- `http://host:porta/admin`
- `http://host:porta/web`
- `http://host:porta/login`
- `http://host:porta/index.html`
- `http://host:porta/viewer`
- `http://host:porta/cam`
- `http://host:porta/video`

## Logins Padrão Comuns

Se encontrar uma interface de login, teste:
- admin / admin
- admin / password
- admin / 123456
- admin / (vazio)
- root / root
- user / user

## Paths RTSP Comuns

Para portas RTSP (554), teste:
- `rtsp://host:554/`
- `rtsp://host:554/stream1`
- `rtsp://host:554/live`
- `rtsp://host:554/cam1`
- `rtsp://host:554/video`
- `rtsp://host:554/ch01`

## O que Procurar

### Interface Web de Câmera:
- Tela de login
- Visualizador de vídeo
- Configurações de câmera
- Lista de canais

### Stream RTSP:
- Vídeo ao vivo
- Múltiplos canais
- Diferentes qualidades

## Troubleshooting

### "Connection refused" ou timeout
- Porta pode estar filtrada por firewall
- Serviço pode estar down
- IP pode ter mudado

### Página HTTP carrega mas não mostra câmera
- Pode precisar de plugin (Flash, ActiveX)
- Tente diferentes navegadores
- Verifique se precisa de credenciais

### RTSP não conecta
- Tente diferentes paths
- Pode precisar de autenticação
- Use VLC para teste inicial