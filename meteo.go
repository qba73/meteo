package meteo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"os"
	"strings"
	"time"

	"github.com/qba73/geonames"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

const (
	libVersion = "0.0.1"
	userAgent  = "Meteo/" + libVersion + "https://github.com/qba73/meteo"
)

type forecastResponseCompact struct {
	Type     string `json:"type"`
	Geometry struct {
		Type        string    `json:"type"`
		Coordinates []float64 `json:"coordinates"`
	} `json:"geometry"`
	Properties struct {
		Meta struct {
			UpdatedAt time.Time `json:"updated_at"`
			Units     struct {
				AirPressureAtSeaLevel string `json:"air_pressure_at_sea_level"`
				AirTemperature        string `json:"air_temperature"`
				CloudAreaFraction     string `json:"cloud_area_fraction"`
				PrecipitationAmount   string `json:"precipitation_amount"`
				RelativeHumidity      string `json:"relative_humidity"`
				WindFromDirection     string `json:"wind_from_direction"`
				WindSpeed             string `json:"wind_speed"`
			} `json:"units"`
		} `json:"meta"`
		Timeseries []struct {
			Time time.Time `json:"time"`
			Data struct {
				Instant struct {
					Details struct {
						AirPressureAtSeaLevel float64 `json:"air_pressure_at_sea_level"`
						AirTemperature        float64 `json:"air_temperature"`
						CloudAreaFraction     float64 `json:"cloud_area_fraction"`
						RelativeHumidity      float64 `json:"relative_humidity"`
						WindFromDirection     float64 `json:"wind_from_direction"`
						WindSpeed             float64 `json:"wind_speed"`
					} `json:"details"`
				} `json:"instant"`
				Next12Hours struct {
					Summary struct {
						SymbolCode string `json:"symbol_code"`
					} `json:"summary"`
				} `json:"next_12_hours"`
				Next1Hours struct {
					Summary struct {
						SymbolCode string `json:"symbol_code"`
					} `json:"summary"`
					Details struct {
						PrecipitationAmount float64 `json:"precipitation_amount"`
					} `json:"details"`
				} `json:"next_1_hours"`
				Next6Hours struct {
					Summary struct {
						SymbolCode string `json:"symbol_code"`
					} `json:"summary"`
					Details struct {
						PrecipitationAmount float64 `json:"precipitation_amount"`
					} `json:"details"`
				} `json:"next_6_hours"`
			} `json:"data"`
		} `json:"timeseries"`
	} `json:"properties"`
}

type CurrentWeather struct {
	UpdatedAt          time.Time
	Time               time.Time
	PressureAtSeaLevel float64
	Temperature        float64
	Precipitation      float64
}

type Forecast struct {
	UpdatedAt time.Time
	Hourly    []HourlyForecast
}

type HourlyForecast struct {
	Time                time.Time
	AirPressure         float64 // in hPa
	AirTemperature      float64 // in Celsius
	CloudAreaFraction   float64 // in "%""
	RelativeHumidity    float64 // in "%"
	WindFromDirection   float64 // in "degrees"
	WindSpeed           float64 // in "m/s"
	PrecipitationAmount float64 // in "mm"
	Summary             string
}

// Location represents geo coordinates.
type Location struct {
	Lat  float64
	Long float64
}

func resolve(ctx context.Context, location string) (Location, error) {
	geonamesUser := os.Getenv("GEONAMES_USER")
	if geonamesUser == "" {
		log.Fatal("Please set environmental variable GEONAMES_USER.")
	}
	resolver, err := geonames.NewClient(geonamesUser)
	if err != nil {
		return Location{}, err
	}
	place, country, err := toPlaceAndCountry(location)
	if err != nil {
		return Location{}, err
	}
	names, err := resolver.GetPlace(place, country, 1)
	if err != nil {
		return Location{}, err
	}
	if len(names) < 1 {
		return Location{}, fmt.Errorf("unable to resolve location: place %s, country %s", place, country)
	}
	return Location{
		Lat:  names[0].Position.Lat,
		Long: names[0].Position.Long,
	}, nil
}

func toPlaceAndCountry(location string) (string, string, error) {
	bits := strings.Split(location, ",")
	if len(bits) < 2 {
		return "", "", fmt.Errorf("parsing place and country from location %s", location)
	}
	return bits[0], bits[1], nil
}

var weatherIconDescription = map[string]string{
	"clearsky":                     "clear sky",
	"fair":                         "fair",
	"partlycloudy":                 "partly cloudy",
	"cloudy":                       "cloudy",
	"fog":                          "fog",
	"lightrain":                    "light rain",
	"rain":                         "rain",
	"heavyrain":                    "heavy rain",
	"lightrainandthunder":          "light rain and thunder",
	"rainandthunder":               "rain and thunder",
	"heavyrainandthunder":          "heavy rain and thunder",
	"lightrainshowers":             "light showers",
	"rainshowers":                  "rain showers",
	"heavyrainshowers":             "heavy rain showers",
	"lightrainshowersandthunder":   "light rain showers and thunder",
	"rainshowersandthunder":        "rain showers and thunder",
	"heavyrainshowersandthunder":   "heavy rain showers and thunder",
	"lightsleet":                   "light sleet",
	"sleet":                        "sleet",
	"heavysleet":                   "heavy sleet",
	"lightsleetandthunder":         "light sleet and thunder",
	"sleetandthunder":              "sleet and thunder",
	"heavysleetandthunder":         "heavy sleet and thunder",
	"lightsleetshowers":            "light sleet showers",
	"sleetshowers":                 "sleet showers",
	"heavysleetshowers":            "heavy sleet showers",
	"lightssleetshowersandthunder": "light sleet showers and thunder",
	"sleetshowersandthunder":       "sleet showers and thunder",
	"heavysleetshowersandthunder":  "heavy sleet showers and thunder",
	"lightsnow":                    "light snow",
	"snow":                         "snow",
	"heavysnow":                    "heavy snow",
	"lightsnowandthunder":          "light snow and thunder",
	"snowandthunder":               "snow and thunder",
	"heavysnowandthunder":          "heavy snow and thunder",
	"lightsnowshowers":             "light snow showers",
	"snowshowers":                  "snow showers",
	"heavysnowshowers":             "heavy snow showers",
	"lightssnowshowersandthunder":  "light snow showers and thunder",
	"snowshowersandthunder":        "snow showers and thunder",
	"heavysnowshowersandthunder":   "heavy snow showers and thunder",
}

func getSymbolDescription(symbol string) string {
	base, suffix, _ := strings.Cut(symbol, "_")
	switch suffix {
	case "day", "night", "polartwilight":
		symbol = base
	}
	return weatherIconDescription[symbol]
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

type option func(*Client) error

func WithUserAgent(ua string) option {
	return func(c *Client) error {
		if ua == "" {
			return errors.New("nil user agent")
		}
		c.UserAgent = ua
		return nil
	}
}

func WithBaseURL(u string) option {
	return func(c *Client) error {
		if u == "" {
			return errors.New("nil base URL")
		}
		c.BaseURL = u
		return nil
	}
}

func WithHTTPClient(hc *http.Client) option {
	return func(c *Client) error {
		if hc == nil {
			return errors.New("nil http client")
		}
		c.HTTPClient = hc
		return nil
	}
}

func WithResolver(rs func(context.Context, string) (Location, error)) option {
	return func(c *Client) error {
		c.Resolve = rs
		return nil
	}
}

// Client represents a weather client
// for the Norwegian Meteorological Institute.
type Client struct {
	UserAgent  string
	BaseURL    string
	HTTPClient *http.Client
	Resolve    func(context.Context, string) (Location, error)
	Debug      io.Writer
}

// NewClient knows how to construct a new default client.
func NewClient(opts ...option) (*Client, error) {
	c := Client{
		UserAgent:  userAgent,
		BaseURL:    getEnv("API_MET_URL", "https://api.met.no"),
		HTTPClient: http.DefaultClient,
		Resolve:    resolve,
	}
	for _, opt := range opts {
		if err := opt(&c); err != nil {
			return nil, err
		}
	}
	return &c, nil
}

// GetWeather returns current weather for given place.
//
// Place string should have format: "<place-name>,<country-code>",
// for example: "London,UK", "Dublin,IE", "Paris,FR", "Warsaw,PL".
func (c *Client) GetWeather(ctx context.Context, place string) (Weather, error) {
	location, err := c.Resolve(ctx, place)
	if err != nil {
		return Weather{}, err
	}
	return c.weather(ctx, location)
}

// GetWeatherForCoordinates returns current weather for a place
// with given coordinates (lat, long)
func (c *Client) GetWeatherForCoordinates(ctx context.Context, lat, long float64) (Weather, error) {
	l := Location{
		Lat:  lat,
		Long: long,
	}
	return c.weather(ctx, l)
}

func (c *Client) weather(ctx context.Context, location Location) (Weather, error) {
	u := fmt.Sprintf("%s/weatherapi/locationforecast/2.0/compact?lat=%.2f&lon=%.2f", c.BaseURL, location.Lat, location.Long)

	var nf forecastResponseCompact
	if err := c.get(ctx, u, &nf); err != nil {
		return Weather{}, err
	}

	if len(nf.Properties.Timeseries) < 1 {
		return Weather{}, fmt.Errorf("invalid response %+v", nf)
	}

	w := Weather{
		Summary: getSymbolDescription(nf.Properties.Timeseries[0].Data.Next1Hours.Summary.SymbolCode),
		Temp:    nf.Properties.Timeseries[0].Data.Instant.Details.AirTemperature,
	}
	return w, nil
}

func (c *Client) Forecast(ctx context.Context, lat, long float64) (Forecast, error) {
	l := Location{
		Lat:  lat,
		Long: long,
	}
	return c.forecast(ctx, l)
}

func (c *Client) forecast(ctx context.Context, location Location) (Forecast, error) {
	u := fmt.Sprintf("%s/weatherapi/locationforecast/2.0/compact?lat=%.2f&lon=%.2f", c.BaseURL, location.Lat, location.Long)

	var nf forecastResponseCompact
	if err := c.get(ctx, u, &nf); err != nil {
		return Forecast{}, err
	}

	if len(nf.Properties.Timeseries) < 1 {
		return Forecast{}, fmt.Errorf("invalid response %+v", nf)
	}

	w := Forecast{
		UpdatedAt: nf.Properties.Meta.UpdatedAt,
	}
	return w, nil
}

func (c *Client) get(ctx context.Context, url string, data any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("creating HTTP request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", c.UserAgent)

	if c.Debug != nil {
		reqDump, err := httputil.DumpRequestOut(req, true)
		if err != nil {
			return fmt.Errorf("dumping HTTP request: %w", err)
		}
		fmt.Fprintln(c.Debug, string(reqDump))
		fmt.Fprintln(c.Debug)
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("sending request: %w", err)
	}
	defer res.Body.Close()
	if c.Debug != nil {
		c.dumpResponse(res)
	}
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("got response code: %v", res.StatusCode)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("reading response body: %w", err)
	}
	if err := json.Unmarshal(body, data); err != nil {
		return fmt.Errorf("unmarshaling response body: %w", err)
	}
	return nil
}

// dumpResponse writes a raw response data to the debug
// output if set, or std error otherwise.
func (c *Client) dumpResponse(res *http.Response) {
	resDump, err := httputil.DumpResponse(res, true)
	if err != nil {
		fmt.Fprintf(c.Debug, "%+v\n", err)
		return
	}
	fmt.Fprintln(c.Debug, string(resDump))
	fmt.Fprintln(c.Debug)
}

// Weather represents weather conditions
// in a geographical region.
type Weather struct {
	Summary string
	Temp    float64
}

// String implements stringer interface.
func (w Weather) String() string {
	return fmt.Sprintf("%s %.1f°C", cases.Title(language.English).String(w.Summary), w.Temp)
}

// GetWeather returns current weather for given
// place and country using default client.
func GetWeather(location string) (Weather, error) {
	ctx := context.Background()
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	c, err := NewClient()
	if err != nil {
		return Weather{}, err
	}
	return c.GetWeather(ctx, location)
}
