[![Go Reference](https://pkg.go.dev/badge/github.com/qba73/meteo.svg)](https://pkg.go.dev/github.com/qba73/meteo)
![GitHub](https://img.shields.io/github/license/qba73/meteo)
![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/qba73/meteo)
[![CodeQL](https://github.com/qba73/meteo/actions/workflows/github-code-scanning/codeql/badge.svg)](https://github.com/qba73/meteo/actions/workflows/github-code-scanning/codeql)
![Maintenance](https://img.shields.io/badge/maintenance-actively--developed-brightgreen.svg)

# meteo

[English](README.md) | **Polski**

`meteo` to biblioteka w języku Go do pobierania danych meteorologicznych i prognoz z serwisu [Yr](https://www.yr.no/en).

> Prognozę pogody w serwisie Yr udostępniają Norweski Instytut Meteorologiczny i NRK.

## Rozwoj projektu

Docelowo `meteo` ma być lekką, niezawodną biblioteką dla aplikacji, które korzystają z prognoz pogody w postaci uporządkowanych danych.

Biblioteka pozostaje niezależna od konkretnych platform automatyki i protokołów komunikacyjnych.

## Integracja z systemami automatyki

[ElektroSoftLab](https://github.com/elektrosoftlab) planuje stworzyć osobną aplikację, która będzie udostępniać prognozy pogody systemom automatyki m.in. za pośrednictwem protokołów MQTT i HTTP.

## Instalacja

```
go get github.com/qba73/meteo
```

## Szybki start

Zgodnie z [zasadami korzystania z API serwisu Yr](https://developer.yr.no/doc/TermsOfService/) ustaw nagłówek `User-Agent` identyfikujący aplikację. Zarejestruj się w serwisie [GeoNames.org](https://www.geonames.org/login) i przypisz swoją nazwę użytkownika do zmiennej środowiskowej `GEO_USERNAME`.

### Pobieranie prognoz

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

Poniższy przykład pokazuje, jak za pomocą pakietu `meteo` współbieżnie pobierać dane pogodowe dla kilku miejscowości.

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

### Korzystanie ze współrzędnych geograficznych

Wyszukiwanie lokalizacji jest realizowane za pomocą biblioteki [geonames](https://github.com/qba73/geonames), klienta usług GeoNames Web Services napisanego w Go.

Biblioteka umożliwia pobieranie współrzędnych geograficznych, wyszukiwanie kodów pocztowych oraz uzyskiwanie informacji o wysokości nad poziomem morza.

### Zastosowania w automatyce

### Aktualność i dostępność danych

### Przykłady

## Plan rozwoju

Celem projektu jest stworzenie lekkiej, niezawodnej i dobrze przetestowanej biblioteki w języku Go do pobierania i przetwarzania prognoz pogody. Szczególną uwagę poświęcamy zastosowaniom w automatyce budynkowej, internecie rzeczy (IoT) i monitorowaniu warunków pogodowych.

### Dane prognostyczne

- [ ] Pobieranie prognoz na podstawie współrzędnych geograficznych.
- [ ] Obsługa prognoz godzinowych i wielodniowych.
- [ ] Udostępnianie danych meteorologicznych w postaci szeregów czasowych.
- [ ] Obsługa dodatkowych parametrów meteorologicznych.
- [ ] Jednoznaczne określenie jednostek miary.
- [ ] Odróżnianie braku danych od wartości zerowych.

### Niezawodność i odporność na błędy

- [ ] Obsługa anulowania operacji za pomocą kontekstu Go oraz konfigurowalnych limitów czasu.
- [ ] Możliwość korzystania z własnego klienta HTTP.
- [ ] Obsługa pamięci podręcznej HTTP i żądań warunkowych.
- [ ] Konfigurowalne zasady ponawiania żądań z wykładniczo rosnącymi odstępami między próbami.
- [ ] Czytelne komunikaty o błędach.
- [ ] Udostępnianie informacji o czasie wygenerowania prognozy i okresie jej ważności.
- [ ] Lepsza obsługa niepełnych lub nietypowych odpowiedzi API.

### Przetwarzanie prognoz

- [ ] Wyznaczanie minimalnej i maksymalnej temperatury w wybranym okresie.
- [ ] Obliczanie sumy opadów w wybranym okresie.
- [ ] Wyznaczanie maksymalnej prognozowanej prędkości wiatru i prędkości wiatru w porywach.
- [ ] Obliczanie średniego zachmurzenia.
- [ ] Filtrowanie prognoz według przedziału czasu.
- [ ] Sprawdzanie aktualności i kompletności prognoz.

### Udogodnienia dla programistów

- [ ] Rozbudowa dokumentacji pakietu i przykładów użycia.
- [ ] Zwiększenie pokrycia kodu testami z wykorzystaniem zapisanych odpowiedzi API.
- [ ] Dodanie testów wydajności parsowania i przetwarzania prognoz.
- [ ] Rozszerzenie możliwości interfejsu wiersza poleceń (CLI) i ulepszenie formatu danych wyjściowych JSON.
- [ ] Ustalenie stabilnego publicznego API i zasad wersjonowania.

### Przykłady zastosowań w automatyce

- [ ] Nawadnianie z uwzględnieniem prognozy pogody.
- [ ] Monitorowanie warunków w szklarni.
- [ ] Ocena ryzyka wystąpienia przymrozków.
- [ ] Sterowanie ogrzewaniem i chłodzeniem na podstawie prognozy pogody.
- [ ] Zarządzanie energią słoneczną.
- [ ] Automatyczne sterowanie roletami i żaluzjami.

Biblioteka pozostanie niezależna od platform automatyki, protokołów komunikacyjnych i producentów urządzeń.

Integracje z systemami automatyki będą rozwijane jako osobne projekty w ramach organizacji [ElektroSoft Lab](https://github.com/elektrosoftlab).

Zachęcamy do zgłaszania pomysłów i współtworzenia projektu.

## Źródło danych pogodowych i warunki ich wykorzystania

> Prognozę pogody w serwisie Yr udostępniają Norweski Instytut Meteorologiczny i NRK.

Aplikacje korzystające z biblioteki `meteo` muszą przestrzegać [warunków korzystania z API MET Norway](https://api.met.no/doc/TermsOfService). W nagłówku `User-Agent` podaj nazwę aplikacji i dane kontaktowe. Przestrzegaj dyrektyw HTTP dotyczących pamięci podręcznej i unikaj zbędnych zapytań do API.

Norweski Instytut Meteorologiczny (MET Norway) udostępnia dane pogodowe na licencji [Creative Commons Uznanie autorstwa 4.0 Międzynarodowe](https://creativecommons.org/licenses/by/4.0/). W aplikacji należy podać źródło danych i wskazać wszelkie zmiany wprowadzone w oryginalnych danych.

## Współtworzenie projektu

Każdy wkład w rozwój projektu jest mile widziany. Możesz poprawić błąd, uzupełnić dokumentację, dodać testy lub zaproponować nową funkcję. Jeśli planujesz większe zmiany, najpierw utwórz zgłoszenie (issue) na GitHubie, aby omówić proponowane rozwiązanie. Pisz kod zgodnie z konwencjami języka Go i dołącz odpowiednie testy. Zadbaj o to, by biblioteka pozostała prosta, niezawodna i przydatna w systemach automatyki.

## Autor

Bibliotekę tworzy i utrzymuje Jakub Jarosz.

W swojej pracy łączę inżynierię oprogramowania, cyberbezpieczeństwo, elektrotechnikę i automatykę budynkową.

Projekt ten wspiera moją pracę nad praktycznymi, niezawodnymi i bezpiecznymi rozwiązaniami z zakresu automatyki w ElektroSoft.

- Strona osobista: https://jarosz.dev
- GitHub: https://github.com/elektrosoftlab
