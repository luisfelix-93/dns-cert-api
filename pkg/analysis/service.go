package analysis

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/google/uuid"
)

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{
		repo: repo,
	}
}

func (s *service) GetHistory(ctx context.Context, target string) ([]*AnalysisResult, error) {
	return s.repo.FindByTarget(ctx, target)
}

func (s *service) GetById(ctx context.Context, id uuid.UUID) (*AnalysisResult, error) {
	return s.repo.FindById(ctx, id)
}

func (s *service) Analyze(ctx context.Context, target string) (*AnalysisResult, error) {
	dnsChan := make(chan *DNSResult)
	sslChan := make(chan *SSLResult)

	go func() {
		dnsChan <- performDNSCheck(target)
	}()

	go func() {
		sslChan <- performSSLCheck(target)
	}()

	var dnsResult *DNSResult
	var sslResult *SSLResult
	for i := 0; i < 2; i++ {
		select {
		case dnsResult = <-dnsChan:
		case sslResult = <-sslChan:
		}
	}

	result := &AnalysisResult{
		ID:        uuid.New(),
		Target:    target,
		Status:    "success",
		CheckedAt: time.Now(),
		DNS:       dnsResult,
		SSL:       sslResult,
	}

	if err := s.repo.Create(ctx, result); err != nil {
		return result, err
	}

	return result, nil
}

func performDNSCheck(target string) *DNSResult {
	var wg sync.WaitGroup
	var mu sync.Mutex // Mutex para proteger o acesso concorrente ao 'result'
	result := &DNSResult{}

	// Registros A (IPv4)
	wg.Add(1)
	go func() {
		defer wg.Done()
		ips, err := net.LookupIP(target)
		if err == nil {
			mu.Lock()
			for _, ip := range ips {
				if ipv4 := ip.To4(); ipv4 != nil {
					result.A = append(result.A, ipv4.String())
				}
			}
			mu.Unlock()
		}
	}()

	// Registros AAAA (IPv6)
	wg.Add(1)
	go func() {
		defer wg.Done()
		ips, err := net.LookupIP(target)
		if err == nil {
			mu.Lock()
			for _, ip := range ips {
				if ipv6 := ip.To16(); ipv6 != nil && ip.To4() == nil {
					result.AAAA = append(result.AAAA, ipv6.String())
				}
			}
			mu.Unlock()
		}
	}()

	// Registros MX (Mail Exchange)
	wg.Add(1)
	go func() {
		defer wg.Done()
		mxs, err := net.LookupMX(target)
		if err == nil {
			mu.Lock()
			for _, mx := range mxs {
				result.MX = append(result.MX, fmt.Sprintf("%d %s", mx.Pref, mx.Host))
			}
			mu.Unlock()
		}
	}()

	// Registros TXT (Text)
	wg.Add(1)
	go func() {
		defer wg.Done()
		txts, err := net.LookupTXT(target)
		if err == nil {
			mu.Lock()
			result.TXT = txts
			mu.Unlock()
		}
	}()

	// Registros NS (Name Server)
	wg.Add(1)
	go func() {
		defer wg.Done()
		nss, err := net.LookupNS(target)
		if err == nil {
			mu.Lock()
			for _, ns := range nss {
				result.NS = append(result.NS, ns.Host)
			}
			mu.Unlock()
		}
	}()

	// Espera todas as goroutines terminarem
	wg.Wait()

	return result
}

func performSSLCheck(target string) *SSLResult {
	result := &SSLResult{}

	dialer := &net.Dialer{
		Timeout: 5 * time.Second,
	}

	config := tls.Config{
		ServerName: target,
		InsecureSkipVerify: true,
	}

	conn, err := tls.DialWithDialer(dialer, "tcp", target+":443", &config)
	if err != nil {
		result.Error = fmt.Sprintf("Falha ao conectar via TLS: %v", err)
		result.IsValid = false
		return result 
	}

	defer conn.Close()

	state := conn.ConnectionState()
	if len(state.PeerCertificates) == 0 {
		result.Error = "O servidor não apresentou nenhum certificado."
		return result
	}

	cert := state.PeerCertificates[0]

	if err := cert.VerifyHostname(target); err != nil {
		result.IsValid = false
		result.Error=fmt.Sprintf("O certificado não é válido para o hostname '%s': %v", target, err)
	} else {
		result.IsValid = true
	}

	result.IssuedTo = cert.Subject.CommonName
	result.IssuedBy = cert.Issuer.CommonName
	result.ValidFrom = cert.NotBefore
	result.ValidUntil = cert.NotAfter
	result.CoveredDomains = cert.DNSNames

	if !cert.NotAfter.IsZero() {
		days := time.Until(cert.NotAfter).Hours() / 24
		if days > 0 {
			result.DaysRemaining = int(days)
		}
	}
	return result
}
