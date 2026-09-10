package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"proyecto-musica/models"
)

type RespuestaiTunes struct {
	Resultados []CancioniTunes `json:"results"`
}

type CancioniTunes struct {
	Titulo  string `json:"trackName"`
	Artista string `json:"artistName"`
	Url     string `json:"previewUrl"`
}

func BuscarEnLinea(termino string) ([]models.Cancion, error) {
	// 1. Sanitizar el término de búsqueda
	terminoSeguro := url.QueryEscape(termino)

	// 2. Construir la URL
	apiUrl := fmt.Sprintf("https://itunes.apple.com/search?term=%s&media=music&limit=5", terminoSeguro)

	// 3. Petición HTTP
	resp, err := http.Get(apiUrl)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// 4. Traducir JSON a nuestro struct intermedio
	var respuestaJSON RespuestaiTunes
	err = json.NewDecoder(resp.Body).Decode(&respuestaJSON)
	if err != nil {
		return nil, err
	}

	// 5. Mapear los datos a nuestro modelo interno (models.Cancion)
	var canciones []models.Cancion

	for _, item := range respuestaJSON.Resultados {
		c := models.Cancion{
			Titulo:  item.Titulo,
			Artista: item.Artista,
			Url:     item.Url,
		}
		canciones = append(canciones, c)
	}

	// 6. Retornar el slice final listo
	return canciones, nil
}
