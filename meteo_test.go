package meteo_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/qba73/meteo"
)

func newTestTLSServerWithPathValidator(testFile string, wantURI string, t *testing.T) *httptest.Server {
	t.Helper()

	ts := httptest.NewTLSServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		gotReqURI := r.RequestURI
		verifyURIs(wantURI, gotReqURI, t)

		f, err := os.Open(testFile)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()

		_, err = io.Copy(rw, f)
		if err != nil {
			t.Fatalf("copying data from file %s to test HTTP server: %v", testFile, err)
		}
	}))
	t.Cleanup(func() {
		ts.Close()
	})
	return ts
}

// verifyURIs is a test helper function that verifies if provided URIs are equal.
func verifyURIs(wanturi, goturi string, t *testing.T) {
	t.Helper()

	wantU, err := url.Parse(wanturi)
	if err != nil {
		t.Fatalf("error parsing URL %q, %v", wanturi, err)
	}
	gotU, err := url.Parse(goturi)
	if err != nil {
		t.Fatalf("error parsing URL %q, %v", wanturi, err)
	}

	if !cmp.Equal(wantU.Path, gotU.Path) {
		t.Fatal(cmp.Diff(wantU.Path, gotU.Path))
	}

	wantQuery, err := url.ParseQuery(wantU.RawQuery)
	if err != nil {
		t.Fatal(err)
	}
	gotQuery, err := url.ParseQuery(gotU.RawQuery)
	if err != nil {
		t.Fatal(err)
	}

	if !cmp.Equal(wantQuery, gotQuery) {
		t.Fatalf("URIs are not equal, \n%s", cmp.Diff(wantQuery, gotQuery))
	}
}

func TestClientRequestsWeatherWithValidPathAndParams(t *testing.T) {
	t.Parallel()

	var called bool
	wantURI := "/weatherapi/locationforecast/2.0/compact?lat=53.86&lon=-9.30"
	testFile := "testdata/response-compact.json"

	ts := httptest.NewTLSServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		gotReqURI := r.RequestURI
		verifyURIs(wantURI, gotReqURI, t)

		f, err := os.Open(testFile)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()

		_, err = io.Copy(rw, f)
		if err != nil {
			t.Fatalf("copying data from file %s to test HTTP server: %v", testFile, err)
		}
		called = true
	}))
	defer ts.Close()

	client, err := meteo.NewClient(
		meteo.WithBaseURL(ts.URL),
		meteo.WithHTTPClient(ts.Client()),
	)
	if err != nil {
		t.Fatal(err)
	}
	client.Resolve = func(ctx context.Context, location string) (meteo.Location, error) {
		return meteo.Location{
			Lat:  53.86,
			Long: -9.30,
		}, nil
	}
	_, err = client.GetWeather(context.Background(), "Dublin,IE")
	if err != nil {
		t.Fatal(err)
	}

	if !called {
		t.Error("handler not called")
	}
}

func TestClientReadsCurrentWeatherOnValidInput(t *testing.T) {
	t.Parallel()

	testFile := "testdata/response-compact.json"
	wantURI := "/weatherapi/locationforecast/2.0/compact?lat=53.86&lon=-9.30"
	ts := newTestTLSServerWithPathValidator(testFile, wantURI, t)

	client, err := meteo.NewClient(
		meteo.WithBaseURL(ts.URL),
		meteo.WithHTTPClient(ts.Client()),
	)
	if err != nil {
		t.Fatal(err)
	}
	client.Resolve = func(ctx context.Context, location string) (meteo.Location, error) {
		return meteo.Location{
			Lat:  53.86,
			Long: -9.30,
		}, nil
	}
	got, err := client.GetWeather(context.Background(), "Castlebar,IE")
	if err != nil {
		t.Errorf("error getting forecast data, %v", err)
	}
	want := meteo.Weather{
		Summary: "rain",
		Temp:    13.7,
	}
	if !cmp.Equal(want, got) {
		t.Error(cmp.Diff(want, got))
	}
}

func TestClientFormatsWeatherInfoOnValidInput(t *testing.T) {
	t.Parallel()

	w := meteo.Weather{
		Summary: "sunny",
		Temp:    -3.12,
	}
	out := bytes.Buffer{}
	fmt.Fprint(&out, w)
	got := out.String()
	want := "Sunny -3.1°C"
	if want != got {
		t.Errorf("want %s, got %s", want, got)
	}
}

func TestCelsiusToFahrenheit(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		celsius float64
		want    float64
	}{
		{name: "equal point", celsius: -40, want: -40},
		{name: "freezing", celsius: 0, want: 32},
		{name: "boiling", celsius: 100, want: 212},
		{name: "mild", celsius: 13.7, want: 56.66},
		{name: "negative fractional", celsius: -3.12, want: 26.384},
		{name: "body temp", celsius: 37, want: 98.6},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := meteo.CelsiusToFahrenheit(tc.celsius)
			if math.Abs(got-tc.want) > 1e-9 {
				t.Errorf("CelsiusToFahrenheit(%v) = %v, want %v", tc.celsius, got, tc.want)
			}
		})
	}
}

func TestWeatherTempFahrenheit(t *testing.T) {
	t.Parallel()

	w := meteo.Weather{Summary: "rain", Temp: 13.7}
	got := w.TempFahrenheit()
	want := 56.66
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("TempFahrenheit() = %v, want %v", got, want)
	}
	if w.String() != "Rain 13.7°C" {
		t.Errorf("String() = %q, want %q", w.String(), "Rain 13.7°C")
	}
}
