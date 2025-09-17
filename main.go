package main

import (
	"flag"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

// PortResult representa o resultado de uma verificação de porta
type PortResult struct {
	Port    int
	Open    bool
	Service string
	Banner  string
}

// Scanner contém as configurações do scanner
type Scanner struct {
	Host      string
	StartPort int
	EndPort   int
	Timeout   time.Duration
	Threads   int
	Results   []PortResult
	mutex     sync.Mutex
}

// Portas comuns para câmeras IP e sistemas de vigilância
var commonCameraPorts = []int{
	80,    // HTTP (interface web)
	443,   // HTTPS (interface web segura)
	554,   // RTSP (Real Time Streaming Protocol)
	8000,  // HTTP alternativo
	8080,  // HTTP proxy/alternativo
	8081,  // HTTP alternativo
	8090,  // HTTP alternativo
	8888,  // HTTP alternativo
	9000,  // HTTP alternativo
	1935,  // RTMP (Real Time Messaging Protocol)
	5000,  // UPnP
	34567, // Dahua DVR
	37777, // Dahua DVR/NVR
	2000,  // Cisco SCCP
	3000,  // Diversos sistemas
	4000,  // Diversos sistemas
	5555,  // Freenet
	6000,  // X11
	7000,  // Diversos sistemas
	8001,  // HTTP alternativo
	8002,  // HTTP alternativo
	8003,  // HTTP alternativo
	8004,  // HTTP alternativo
	8005,  // HTTP alternativo
	8100,  // HTTP alternativo
	8200,  // HTTP alternativo
	8300,  // HTTP alternativo
	8400,  // HTTP alternativo
	8500,  // HTTP alternativo
	8600,  // HTTP alternativo
	8700,  // HTTP alternativo
	8800,  // HTTP alternativo
	8900,  // HTTP alternativo
	9001,  // HTTP alternativo
	9002,  // HTTP alternativo
	9080,  // HTTP alternativo
	9090,  // HTTP alternativo
	9999,  // HTTP alternativo
}

// NewScanner cria uma nova instância do scanner
func NewScanner(host string, startPort, endPort int, timeout time.Duration, threads int) *Scanner {
	return &Scanner{
		Host:      host,
		StartPort: startPort,
		EndPort:   endPort,
		Timeout:   timeout,
		Threads:   threads,
		Results:   make([]PortResult, 0),
	}
}

// scanPort verifica se uma porta específica está aberta
func (s *Scanner) scanPort(port int) {
	address := fmt.Sprintf("%s:%d", s.Host, port)
	conn, err := net.DialTimeout("tcp", address, s.Timeout)

	result := PortResult{
		Port: port,
		Open: false,
	}

	if err == nil {
		result.Open = true
		result.Service = s.detectService(port)
		result.Banner = s.getBanner(conn)
		conn.Close()
	}

	s.mutex.Lock()
	s.Results = append(s.Results, result)
	s.mutex.Unlock()

	if result.Open {
		fmt.Printf("[+] Porta %d ABERTA - Serviço: %s\n", port, result.Service)
		if result.Banner != "" {
			fmt.Printf("    Banner: %s\n", result.Banner)
		}
	}
}

// detectService tenta identificar o serviço baseado na porta
func (s *Scanner) detectService(port int) string {
	services := map[int]string{
		80:    "HTTP (Provável interface web de câmera)",
		443:   "HTTPS (Interface web segura)",
		554:   "RTSP (Stream de vídeo)",
		8000:  "HTTP (Interface alternativa)",
		8080:  "HTTP (Proxy/Interface alternativa)",
		8081:  "HTTP (Interface alternativa)",
		8090:  "HTTP (Interface alternativa)",
		8888:  "HTTP (Interface alternativa)",
		9000:  "HTTP (Interface alternativa)",
		1935:  "RTMP (Stream de vídeo)",
		5000:  "UPnP (Descoberta automática)",
		34567: "Dahua DVR",
		37777: "Dahua DVR/NVR",
		2000:  "Cisco SCCP",
	}

	if service, exists := services[port]; exists {
		return service
	}

	// Portas HTTP alternativas (8xxx e 9xxx)
	if (port >= 8000 && port <= 8999) || (port >= 9000 && port <= 9999) {
		return "HTTP (Possível interface web de câmera)"
	}

	return "Serviço desconhecido"
}

// getBanner tenta obter informações do serviço
func (s *Scanner) getBanner(conn net.Conn) string {
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	buffer := make([]byte, 1024)
	n, err := conn.Read(buffer)
	if err != nil {
		return ""
	}

	banner := string(buffer[:n])
	banner = strings.TrimSpace(banner)
	if len(banner) > 100 {
		banner = banner[:100] + "..."
	}

	return banner
}

// Run executa o scanner
func (s *Scanner) Run() {
	fmt.Printf("Iniciando scanner de portas para %s\n", s.Host)
	fmt.Printf("Range de portas: %d-%d\n", s.StartPort, s.EndPort)
	fmt.Printf("Timeout: %v\n", s.Timeout)
	fmt.Printf("Threads: %d\n\n", s.Threads)

	var wg sync.WaitGroup
	portChan := make(chan int, s.Threads)

	// Inicia workers
	for i := 0; i < s.Threads; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for port := range portChan {
				s.scanPort(port)
			}
		}()
	}

	// Envia portas para o canal
	go func() {
		defer close(portChan)
		for port := s.StartPort; port <= s.EndPort; port++ {
			portChan <- port
		}
	}()

	wg.Wait()
}

// ScanCommonPorts escaneia apenas as portas comuns de câmeras
func (s *Scanner) ScanCommonPorts() {
	fmt.Printf("Escaneando portas comuns de câmeras em %s\n", s.Host)
	fmt.Printf("Portas a verificar: %v\n", commonCameraPorts)
	fmt.Printf("Timeout: %v\n\n", s.Timeout)

	var wg sync.WaitGroup
	portChan := make(chan int, s.Threads)

	// Inicia workers
	for i := 0; i < s.Threads; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for port := range portChan {
				s.scanPort(port)
			}
		}()
	}

	// Envia portas para o canal
	go func() {
		defer close(portChan)
		for _, port := range commonCameraPorts {
			portChan <- port
		}
	}()

	wg.Wait()
}

// PrintResults exibe um resumo dos resultados
func (s *Scanner) PrintResults() {
	fmt.Printf("\n=== RESUMO DOS RESULTADOS ===\n")

	openPorts := make([]PortResult, 0)
	for _, result := range s.Results {
		if result.Open {
			openPorts = append(openPorts, result)
		}
	}

	if len(openPorts) == 0 {
		fmt.Println("Nenhuma porta aberta encontrada.")
		return
	}

	fmt.Printf("Portas abertas encontradas: %d\n\n", len(openPorts))

	for _, result := range openPorts {
		fmt.Printf("Porta %d - %s\n", result.Port, result.Service)
		if result.Banner != "" {
			fmt.Printf("  Banner: %s\n", result.Banner)
		}

		// Sugestões de acesso
		if result.Port == 80 || (result.Port >= 8000 && result.Port <= 8999) || (result.Port >= 9000 && result.Port <= 9999) {
			fmt.Printf("  Acesso: http://%s:%d/\n", s.Host, result.Port)
		} else if result.Port == 443 {
			fmt.Printf("  Acesso: https://%s:%d/\n", s.Host, result.Port)
		} else if result.Port == 554 {
			fmt.Printf("  Stream RTSP: rtsp://%s:%d/\n", s.Host, result.Port)
		}
		fmt.Println()
	}
}

func main() {
	var (
		host       = flag.String("host", "", "Host ou IP alvo (obrigatório)")
		startPort  = flag.Int("start", 1, "Porta inicial")
		endPort    = flag.Int("end", 65535, "Porta final")
		timeout    = flag.Duration("timeout", 2*time.Second, "Timeout para conexão")
		threads    = flag.Int("threads", 100, "Número de threads")
		commonOnly = flag.Bool("common", false, "Escanear apenas portas comuns de câmeras")
		help       = flag.Bool("help", false, "Mostrar ajuda")
	)

	flag.Parse()

	if *help {
		fmt.Println("Camera Port Scanner - Scanner de portas para sistemas de câmeras")
		fmt.Println("\nUso:")
		fmt.Println("  go run main.go -host=IP_OU_HOST [opções]")
		fmt.Println("\nExemplos:")
		fmt.Println("  go run main.go -host=192.168.1.100 -common")
		fmt.Println("  go run main.go -host=exemplo.com -start=8000 -end=9000")
		fmt.Println("\nOpções:")
		flag.PrintDefaults()
		return
	}

	if *host == "" {
		fmt.Println("Erro: Host é obrigatório")
		fmt.Println("Use -help para ver as opções disponíveis")
		return
	}

	// Remove o esquema se presente
	*host = strings.TrimPrefix(*host, "http://")
	*host = strings.TrimPrefix(*host, "https://")

	// Remove a porta se presente no host
	if strings.Contains(*host, ":") {
		parts := strings.Split(*host, ":")
		*host = parts[0]
	}

	scanner := NewScanner(*host, *startPort, *endPort, *timeout, *threads)

	if *commonOnly {
		scanner.ScanCommonPorts()
	} else {
		scanner.Run()
	}

	scanner.PrintResults()
}
