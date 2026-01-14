package parser

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	// Match both --location and -L for URL, handling quoted URLs and multiline
	urlRegex = regexp.MustCompile(`(?m)(?:--location|-L)\s+(?:'([^']+)'|"([^"]+)"|([^\s]+))`)
	// Match both --header and -H for headers, handling quoted headers and multiline
	headerRegex = regexp.MustCompile(`(?m)(?:--header|-H)\s+(?:'([^']+)'|"([^"]+)"|([^\s]+))`)
)

// ParseCurl extrae la información de un comando curl
func ParseCurl(curlCmd string) (*RequestData, error) {
	// Normalize the input string
	curlCmd = strings.TrimSpace(curlCmd)

	reqData := &RequestData{
		Method:  "GET", // Método por defecto
		Headers: make(map[string]string),
	}

	// Extraer URL
	urlMatches := urlRegex.FindStringSubmatch(curlCmd)
	if len(urlMatches) < 2 {
		return nil, fmt.Errorf("no se pudo encontrar la URL en el comando curl")
	}

	// Obtener la primera coincidencia no vacía
	var url string
	for i := 1; i < len(urlMatches); i++ {
		if urlMatches[i] != "" {
			url = urlMatches[i]
			break
		}
	}
	if url == "" {
		return nil, fmt.Errorf("no se pudo extraer la URL del comando curl")
	}

	// Limpiar URL
	url = strings.Trim(url, "'\"")
	reqData.URL = url

	// Extraer headers
	headerMatches := headerRegex.FindAllStringSubmatch(curlCmd, -1)

	for _, match := range headerMatches {
		// Obtener la primera coincidencia no vacía
		var header string
		for i := 1; i < len(match); i++ {
			if match[i] != "" {
				header = match[i]
				break
			}
		}
		if header == "" {
			continue
		}

		// Limpiar header y dividir en key-value
		header = strings.Trim(header, "'\"")
		parts := strings.SplitN(header, ":", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		// Asegurarse de que el valor no esté vacío
		if value == "" {
			continue
		}

		reqData.Headers[key] = value
	}

	// Debug: extract headers
	fmt.Println("\nExtract headers:")
	for key, value := range reqData.Headers {
		fmt.Printf("  %s: %s\n", key, value)
	}

	// Determinar método HTTP desde headers
	if method, ok := reqData.Headers["X-HTTP-Method-Override"]; ok {
		reqData.Method = method
		delete(reqData.Headers, "X-HTTP-Method-Override")
	}

	return reqData, nil
}
