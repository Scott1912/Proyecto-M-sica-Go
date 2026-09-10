package downloader

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

// Antes solo recibia la URL
// ahora también será el nombre deseado para el archivo siendo Artista_Canción
// la manera en que será armado el nombre
func DescargarCancion(urlCancion string, nombreArchivo string) (string, error) {
	// validamos que no este vacía y que empiece con "http"
	// validamos si empieza con "http", si no empieza nos devuelve False, pero como queremos que se ejecute el if, usamos ! para que cambie a Tru
	if urlCancion == "" || !strings.HasPrefix(urlCancion, "http") {
		return "", fmt.Errorf("URL inválida")
	}

	//Obtenemos la canción
	resp, err := http.Get(urlCancion)
	if err != nil {
		return "", err // Si falla la red (sin internet, URL no existe, etc.)
	}
	defer resp.Body.Close() // Se ejecutará automáticamente cuando la función termine, PARA CERRAR EL PROCESO DE LLAMADA

	//Limpiamos el nombre de la canción para que no tenga algún caracter inválido
	nombreLimpio := strings.ReplaceAll(nombreArchivo, "/", "-")
	nombreLimpio = strings.ReplaceAll(nombreLimpio, "//", "-")

	// Le agregamos .mp3 en caso de no ESTAR EN EL NOMBRE
	// Si el nombre no termina en .mp3, se lo agregamos
	if !strings.HasSuffix(nombreLimpio, ".mp3") {
		nombreLimpio += ".mp3"
	}

	//Creamos nuestro archivo de manera local en donde se guardara nuestra canción2
	archivo, err := os.Create(nombreLimpio)
	if err != nil {
		return "", err
	}
	defer archivo.Close() // Garantiza que el archivo se guarde y se cierre

	//Copia la información recibida de la WEB
	_, err = io.Copy(archivo, resp.Body)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Canción guardada con éxito como: %s", nombreLimpio), nil
}
