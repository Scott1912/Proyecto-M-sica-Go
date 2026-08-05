package downloader

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

func DescargarCancion(urlCancion string) (string, error) {
	// validamos que no este vacía
	if urlCancion == "" {
		return "", fmt.Errorf("URL inválida")
	}
	// validamos que empiece con "http"
	if !strings.HasPrefix(urlCancion, "http") { // validamos si empieza con "http", si no empieza nos devuelve False, pero como queremos que se ejecute el if, usamos ! para que cambie a True
		return "", fmt.Errorf("URL inválida")
	}
	// Simulamos el proceso de descarga y el return devuleve el resultado de Exito
	//fmt.Println("...Conectando... ")

	//Obtenemos la canción
	resp, err := http.Get(urlCancion)
	if err != nil {
		return "", err // Si falla la red (sin internet, URL no existe, etc.)
	}
	defer resp.Body.Close() // Se ejecutará automáticamente cuando la función termine, PARA CERRAR EL PROCESO DE LLAMADA

	//Creamos nuestro archivo de manera local en donde se guardara nuestra canción2
	archivo, err := os.Create("cancion_prueba2.mp3")
	if err != nil {
		return "", err
	}
	defer archivo.Close() // Garantiza que el archivo se guarde y se cierre
	// AGREGA ESTO TEMPORALMENTE PARA VER LA RUTA EXACTA
	//fmt.Println("📍 Guardando archivo en:", archivo.Name())

	//Copia la información recibida de la WEB
	_, err = io.Copy(archivo, resp.Body)
	if err != nil {
		return "", err
	}
	return "Canción descargada con exito", nil
}
