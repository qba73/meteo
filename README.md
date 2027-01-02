[![Go Reference](https://pkg.go.dev/badge/github.com/qba73/meteo.svg)](https://pkg.go.dev/github.com/qba73/meteo)
![GitHub](https://img.shields.io/github/license/qba73/meteo)
![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/qba73/meteo)
[![CodeQL](https://github.com/qba73/meteo/actions/workflows/github-code-scanning/codeql/badge.svg)](https://github.com/qba73/meteo/actions/workflows/github-code-scanning/codeql)
![Maintenance](https://img.shields.io/badge/maintenance-actively--developed-brightgreen.svg)

# meteo

**English** | [Polski](README.pl.md)

`meteo` is a Go client library for the weather and meteorological forecast from [Yr](https://www.yr.no/en).

> Weather forecast from Yr, delivered by the Norwegian Meteorological Institute and NRK.

## Project direction

The long-term goal is to provide a lightweight, reliable and
well-tested Go library for applications that consume structured
weather forecast data.

The library is intended to remain independent of individual
automation platforms and communication protocols.

## Automation integrations

A planned companion application from [ElektroSoftLab](https://github.com/elektrosoftlab) will make
forecast data available to automation systems through standard
communication interfaces, including MQTT and HTTP.

## Installation

```
go get github.com/qba73/meteo
```

## Quick start

You must register your user agent string in the [YR.NO service](https://developer.yr.no/doc/TermsOfService/) and your user name at the [GeoNames.org](https://www.geonames.org/login).


### Retrieving forecasts

```go
package main

import (
	"fmt"

	"github.com/qba73/meteo"
)

func main() {
	// Export GEO_USERNAME Env Var (you registered at geonames.org)

	// Get current weather for given location.
	weather, err := meteo.GetWeather("Vilnius,LT")
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(weather)
	// Cloudy 4.2°C

	fmt.Println(weather.Summary)
	// cloudy

	fmt.Println(weather.Temp)
	// 4.2
}
```

The code sample below shows a basic example of how the meteo package can fetch weather statuses concurrently.

```go
package main

import (
	"fmt"
	"time"

	"github.com/qba73/meteo"
)

func main() {
	start := time.Now()
	ch := make(chan string)

	locations := []string{
		"Vilnius,LT", "Dublin,IE", "London,UK", "Berlin,DE",
		"Belfast,UK", "Castlebar,IE", "Killarney,IE",
		"Warsaw,PL", "Lodz,PL", "Vienna,AT"}

	for _, loc := range locations {
		go getWeather(loc, ch)
	}

	for range locations {
		fmt.Println(<-ch)
	}

	fmt.Printf("%.2fs elapsed\n", time.Since(start).Seconds())
}

func getWeather(location string, ch chan<- string) {
	start := time.Now()

	weather, err := meteo.GetWeather(location)
	if err != nil {
		ch <- fmt.Sprint(err)
		return
	}
	sec := time.Since(start).Seconds()
	ch <- fmt.Sprintf("%.2fs Location: %s, Weather: %s", sec, location, weather)
}
```

### Geographical data

Location lookup is provided by [geonames](https://github.com/qba73/geonames),
a Go client for GeoNames Web Services.

The library provides geographical coordinates, postal code lookups and elevation data.

### Automation use cases

### Data freshness and availability

### Examples

## Roadmap

The project aims to provide a lightweight, reliable and well-tested
Go library for retrieving and processing weather forecasts, with
attention to building automation, IoT and environmental
monitoring applications.

### Forecast data

- [ ] Retrieve forecasts using geographical coordinates.
- [ ] Support hourly and multi-day forecasts.
- [ ] Expose structured meteorological time series.
- [ ] Support additional meteorological parameters.
- [ ] Provide explicit units of measurement.
- [ ] Distinguish missing data from zero values.

### Reliability and resilience

- [ ] Support context cancellation and configurable timeouts.
- [ ] Support custom HTTP clients.
- [ ] Implement HTTP caching and conditional requests.
- [ ] Support configurable retry policies with exponential backoff.
- [ ] Provide meaningful errors.
- [ ] Expose forecast generation and validity timestamps.
- [ ] Improve handling of incomplete and unexpected API responses.

### Forecast processing

- [ ] Calculate minimum and maximum temperatures over a given period.
- [ ] Calculate accumulated precipitation over a given period.
- [ ] Determine maximum forecast wind speed and gusts.
- [ ] Calculate average cloud coverage.
- [ ] Support filtering forecasts by time range.
- [ ] Provide forecast freshness and completeness checks.

### Developer experience

- [ ] Expand package documentation and usage examples.
- [ ] Improve test coverage using recorded API responses.
- [ ] Add benchmarks for forecast parsing and processing.
- [ ] Improve CLI functionality and JSON output.
- [ ] Establish a stable public API and versioning strategy.

### Automation examples

- [ ] Weather-aware irrigation.
- [ ] Greenhouse environmental monitoring.
- [ ] Frost risk assessment.
- [ ] Predictive heating and cooling.
- [ ] Solar energy management.
- [ ] Automated shading.

The library will remain independent of individual automation
platforms, communication protocols and hardware manufacturers.

Automation integrations will be developed as separate projects
within the [ElektroSoft Lab](https://github.com/elektrosoftlab)
organisation.

Suggestions and contributions are welcome.

## Weather data attribution

> Weather forecast from Yr, delivered by the Norwegian Meteorological Institute and NRK.

Applications using `meteo` library must comply with the [MET Norway API Terms of Service](https://api.met.no/doc/TermsOfService?utm_source=chatgpt.com). This includes identifying requests with a descriptive User-Agent containing application and contact information, respecting HTTP caching directives, and avoiding unnecessary API requests. Weather data is provided by the Norwegian Meteorological Institute (MET Norway) under the [Creative Commons Attribution 4.0 International License](https://creativecommons.org/licenses/by/4.0/). Applications must provide appropriate attribution and indicate any modifications to the original data.




## Contributing

Contributions are welcome! Whether you are fixing a bug, improving documentation, adding tests, or proposing a new feature, your input is appreciated. Please open an issue before making significant changes to discuss the proposed approach. Contributions should follow idiomatic Go practices, include relevant tests, and preserve the library’s focus on simplicity, reliability, and suitability for automation systems.

## Author

Developed and maintained by Jakub Jarosz.

I work at the intersection of software engineering, cybersecurity,
electrical engineering and building automation.

This project supports my work on practical, reliable and secure
automation solutions at ElektroSoft.

- Personal website: https://jarosz.dev
- GitHub: https://github.com/elektrosoftlab