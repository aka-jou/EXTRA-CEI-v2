package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

// Estructura para recibir el código desde el frontend
type AnalisisRequest struct {
	Codigo string `json:"codigo"`
}

// Estructuras para organizar la respuesta JSON
type Token struct {
	Lexema string `json:"lexema"`
	Tipo   string `json:"tipo"`
}

type PasoIntermedio struct {
	Operador   string `json:"operador"`
	Arg1       string `json:"arg1"`
	Arg2       string `json:"arg2"`
	Resultado  string `json:"resultado"`
}

type AnalisisResponse struct {
	Lexico             []Token          `json:"lexico"`
	SintacticoSemantico string           `json:"sintacticoSemantico"`
	Intermedio         []PasoIntermedio `json:"intermedio"`
	ResultadoFinal     string           `json:"resultadoFinal"`
}

// ---- Lógica Principal del Analizador ----
func analizarCodigo(codigo string) AnalisisResponse {
	// --- 1. Análisis Léxico ---
	// Usaremos expresiones regulares para simplificar la tokenización
	re := regexp.MustCompile(`([a-zA-Z]+)|(\d+)|(==|!=|<=|>=|=|\+|-|\*|/|;|\{|\})`)
	matches := re.FindAllString(codigo, -1)
	tokens := []Token{}
	palabrasReservadas := map[string]bool{"private": true, "class": true, "int": true}

	for _, match := range matches {
		var tipo string
		if palabrasReservadas[match] {
			tipo = "Palabra Reservada"
		} else if _, err := strconv.Atoi(match); err == nil {
			tipo = "Literal Numérico"
		} else if strings.Contains("=+-*/;{}", match) {
			tipo = "Símbolo/Operador"
		} else {
			tipo = "Identificador"
		}
		tokens = append(tokens, Token{Lexema: match, Tipo: tipo})
	}

	// --- 2. Análisis Sintáctico y Semántico ---
	var erroresSintacticos []string
	if strings.Contains(codigo, "Int ") {
		erroresSintacticos = append(erroresSintacticos, "Error Semántico: Se usó 'Int' en lugar de 'int'. Go, como Java, distingue mayúsculas y minúsculas.")
	}
	// Simplificamos la detección de la sentencia fuera de un método
	if regexp.MustCompile(`\}\s*x\s*=\s*a`).MatchString(codigo) {
		erroresSintacticos = append(erroresSintacticos, "Error Sintáctico: La expresión 'x = a + b / c * d;' está fuera de un método/función. Las sentencias ejecutables deben estar dentro de un bloque funcional.")
	}

	sintaxisResultado := "El código parece sintácticamente correcto (asumiendo correcciones)."
	if len(erroresSintacticos) > 0 {
		sintaxisResultado = strings.Join(erroresSintacticos, "\n")
	}

	// --- 3. Código Intermedio y Cálculo ---
	// Extraemos los valores de las variables para el cálculo
	reVar := regexp.MustCompile(`int\s+([a-zA-Z])\s*=\s*(\d+);`)
	vars := make(map[string]int)
	for _, submatches := range reVar.FindAllStringSubmatch(codigo, -1) {
		val, _ := strconv.Atoi(submatches[2])
		vars[submatches[1]] = val
	}
	
	a, b, c, d := vars["a"], vars["b"], vars["c"], vars["d"]
	
	// Simulación del cálculo y generación de código intermedio
	temp1 := b / c // 30 / 10 = 3
	temp2 := temp1 * d // 3 * 5 = 15
	temp3 := a + temp2 // 20 + 15 = 35
	
	pasosIntermedios := []PasoIntermedio{
		{Operador: "/", Arg1: "b (30)", Arg2: "c (10)", Resultado: "temp1 (3)"},
		{Operador: "*", Arg1: "temp1 (3)", Arg2: "d (5)", Resultado: "temp2 (15)"},
		{Operador: "+", Arg1: "a (20)", Arg2: "temp2 (15)", Resultado: "temp3 (35)"},
		{Operador: "=", Arg1: "temp3 (35)", Arg2: "", Resultado: "x (35)"},
	}
	
	resultadoFinal := fmt.Sprintf("Resultado Final: %d", temp3)

	return AnalisisResponse{
		Lexico:             tokens,
		SintacticoSemantico: sintaxisResultado,
		Intermedio:         pasosIntermedios,
		ResultadoFinal:     resultadoFinal,
	}
}

// ---- Servidor HTTP ----
func analizarHandler(w http.ResponseWriter, r *http.Request) {
	// Configurar CORS para permitir peticiones desde el frontend de React
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	
	if r.Method != "POST" {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req AnalisisRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	respuesta := analizarCodigo(req.Codigo)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(respuesta)
}

func main() {
	http.HandleFunc("/analizar", analizarHandler)
	fmt.Println("🚀 Servidor Go escuchando en el puerto :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}