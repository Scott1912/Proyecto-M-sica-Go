package main

// NOTAS PARA MODIFICAR:
// Modificar la función de entrada, para que permita que el usuario ingrese espacios y se corte hasta un TAB
// hacerlo en el CASE 1
import (
	"bufio"
	"fmt"
	"os"
	"strings"

	// Importamos nuestros paquetes locales
	"proyecto-musica/api"
	"proyecto-musica/downloader"
)

func main() {
	//El catalogo de aquí ya no es necesareo

	fmt.Println("¡Bienvenido a tu Music Downloader en Go!")

	// 2. Bucle infinito para mantener el menú activo hasta que el usuario decida salir
	for {
		fmt.Println("\n--- MENÚ PRINCIPAL ---")
		fmt.Println("1. Buscar canción")
		fmt.Println("2. Descargar por enlace directo")
		fmt.Println("3. Salir")
		fmt.Println("4. Agregar canción")
		fmt.Print("Selecciona una opción: ")

		var opcion int
		fmt.Scanln(&opcion) // Lee la opción del usuario

		switch opcion {
		case 1: // Búsqueda de la canción
			fmt.Print("\nIntroduce el término de búsqueda (ej. artista o canción): ")
			reader := bufio.NewReader(os.Stdin)
			//Lee hasta encontrar el salto de línea (\n)
			busqueda, _ := reader.ReadString('\n')
			// Es CRUCIAL eliminar el salto de línea al final
			busqueda = strings.TrimSpace(busqueda)

			fmt.Println("\nResultados encontrados:")

			resultados, err := api.BuscarEnLinea(busqueda)
			if err != nil {
				fmt.Printf("No se encontraron resultados")
			}

			for i, cancion := range resultados {
				fmt.Printf("%d. %s - %s\n   URL: %s\n", i+1, cancion.Titulo, cancion.Artista, cancion.Url)
			}

		case 2: // Lógica de simulación de descarga
			fmt.Print("\nIntroduce el enlace de la canción: ")
			var enlace string
			fmt.Scanln(&enlace)

			//Aquí metemos la función que por el momento simula la descarga
			mensaje, err := downloader.DescargarCancion(enlace)
			if err != nil {
				fmt.Printf("Error al descargar: %v\n", err) //Usamos %v en fmt.Printf para imprimir el valor del objeto err
			} else {
				fmt.Printf(" %s\n", mensaje)
			}

		case 3:
			fmt.Println("\n¡Gracias por usar Music Downloader! Hasta luego.")
			return // Rompe el main y termina el programa, si colocara break, solamente saldría del for y seguiría ejecutando cualquier código después del cierre del for

		default:
			fmt.Println("Opción no válida. Intenta de nuevo.")
		}
	}
}
