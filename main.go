package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
)

type WeatherResponse struct {
	City        string  `json:"city"`
	Temperature float64 `json:"temperature"`
	Description string  `json:"description"`
	Humidity    int     `json:"humidity"`
	FeelsLike   float64 `json:"feels_like"`
	Pressure    int     `json:"pressure"`
	weatherIcon string
}

type ForecastResponse struct {
}

func getWeather(city string) (*WeatherResponse, error) {
	apiKey := os.Getenv("OPENWEATHER_API_KEY")
	url := fmt.Sprintf("https://api.openweathermap.org/data/2.5/weather?q=%s,&appid=%s&units=metric&lang=es", city, apiKey)

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	//fmt.Println(string(body)) // Para debug

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("ciudad no encontrada o error de API")
	}

	var data map[string]interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, err
	}

	mainData := data["main"].(map[string]interface{})
	weatherArray := data["weather"].([]interface{})
	weatherDesc := weatherArray[0].(map[string]interface{})

	return &WeatherResponse{
		City:        data["name"].(string),
		Temperature: mainData["temp"].(float64),
		Description: weatherDesc["description"].(string),
		Humidity:    int(mainData["humidity"].(float64)),
		FeelsLike:   mainData["feels_like"].(float64),
		Pressure:    int(mainData["pressure"].(float64)),
		weatherIcon: weatherDesc["icon"].(string),
	}, nil
}

/*func getForecast(city string) (*ForecastResponde, error) {

}*/

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No se pudo cargar .env, asegurate de tener tus variables de entorno")
	}

	token := os.Getenv("DISCORD_TOKEN")
	dg, err := discordgo.New("Bot " + token)
	if err != nil {
		log.Fatalf("Error creando sesión: %v", err)
	}

	dg.AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		if i.Type != discordgo.InteractionApplicationCommand {
			return
		}

		if i.ApplicationCommandData().Name == "weather" {
			city := i.ApplicationCommandData().Options[0].StringValue()

			// Primero defer
			s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
			})

			// Obtener clima
			weather, err := getWeather(city)
			var embed *discordgo.MessageEmbed
			//var content string
			if err != nil {
				//content = fmt.Sprintf("❌ No se pudo obtener el clima para %s", city)
				embed = &discordgo.MessageEmbed{
					Title:       "❌ Error",
					Description: fmt.Sprintf("No se pudo obtener el clima para %s", city),
					Color:       0xFF0000, // Rojo
				}
			} else {
				//content = fmt.Sprintf("🌤 Clima en %s:\nTemperatura: %.1f°C\nSensación termica: %.1fºC\nHumedad: %d%%\nDescripción: %s\nPresión: %d hPa",
				//weather.City, weather.Temperature, weather.FeelsLike, weather.Humidity, weather.Description, weather.Pressure)

				embed = &discordgo.MessageEmbed{
					Title: fmt.Sprintf("Clima actual de: %s", weather.City),
					Color: 0x00BFFF, // Azul
					Thumbnail: &discordgo.MessageEmbedThumbnail{
						URL: fmt.Sprintf("http://openweathermap.org/img/wn/%s.png", weather.weatherIcon),
					},
					Description: weather.Description,
					Fields: []*discordgo.MessageEmbedField{
						{
							Name:   "Datos básicos",
							Inline: false,
						},
						{
							Name:   "Temperatura",
							Value:  fmt.Sprintf("%.1f °C", weather.Temperature),
							Inline: true,
						},
						{
							Name:   "Sensación térmica",
							Value:  fmt.Sprintf("%.1f ºC", weather.FeelsLike),
							Inline: true,
						},
						{
							Name:   "Humedad",
							Value:  fmt.Sprintf("%d%%", weather.Humidity),
							Inline: true,
						},
						{
							Name:   "Presión atmosférica",
							Value:  fmt.Sprintf("%d mbar", weather.Pressure),
							Inline: true,
						},
					},
				}
			}

			// Enviar respuesta real
			/*s.FollowupMessageCreate(i.Interaction, true, &discordgo.WebhookParams{
				Content: content,
			})*/

			_, err = s.FollowupMessageCreate(i.Interaction, true, &discordgo.WebhookParams{
				Embeds: []*discordgo.MessageEmbed{embed},
			})
			if err != nil {
				log.Println("Error enviando embed:", err)
			}
		}
	})

	err = dg.Open()
	if err != nil {
		log.Fatalf("No se pudo abrir sesión: %v", err)
	}
	defer dg.Close()

	// Registrar comando /weather
	_, err = dg.ApplicationCommandCreate(dg.State.User.ID, "", &discordgo.ApplicationCommand{
		Name:        "weather",
		Description: "Obtén el clima de una ciudad",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "city",
				Description: "Nombre de la ciudad",
				Required:    true,
			},
		},
	})
	if err != nil {
		log.Fatalf("No se pudo registrar comando: %v", err)
	}

	// Registrar comando /forecast
	_, err = dg.ApplicationCommandCreate(dg.State.User.ID, "", &discordgo.ApplicationCommand{
		Name:        "forecast",
		Description: "Pronóstico ",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "city",
				Description: "Nombre de la ciudad",
				Required:    true,
			},
		},
	})
	if err != nil {
		log.Fatalf("No se pudo registrar comando: %v", err)
	}

	fmt.Println("Bot corriendo. Presiona CTRL+C para salir.")
	select {} // Mantener el bot corriendo
}
