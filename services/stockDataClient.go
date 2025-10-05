package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"

	log "github.com/sirupsen/logrus"

	"github.com/jjamieson1/stock-performance/appcontext"
	"github.com/jjamieson1/stock-performance/models"
)

type LocalAppContext struct {
	*appcontext.AppContext
}

func GetData(symbol string) error {
	// Placeholder implementation

	apiKey := os.Getenv("FINKEY") // Ensure your API key is stored securely
	client := &http.Client{}
	req, err := http.NewRequest(
		"GET",
		"https://www.alphavantage.co/query?function=TIME_SERIES_DAILY&symbol="+symbol+"&apikey="+apiKey,
		nil)

	if err != nil {
		log.Errorf("error preparing API client connection: %v", err.Error())
	}
	var stocks models.StockResponse
	req.Header.Add("Accept", "application/json")
	req.Header.Add("Content-Type", "application/json")

	res, err := client.Do(req)
	if err != nil {
		message := fmt.Sprintf("error calling the provider service, with error: %v", err.Error())
		log.Error(message)
		return err
	}

	if res.StatusCode != 200 {
		err = errors.New("error 401")
	}

	b, err := io.ReadAll(res.Body)
	if err != nil {
		log.Errorf("unable to read response with error: %v", err.Error())
	}
	defer res.Body.Close()
	log.Errorf("server responded with %v and body %+v", res.StatusCode, string(b))
	err = json.Unmarshal(b, &stocks)
	if err != nil {
		log.Errorf("unable to read body with error: %v", err.Error())
	}
	return nil
}

func (a *LocalAppContext) storeResponseData(stocks models.StockResponse) error {

	for dateStr, daily := range stocks.TimeSeriesDaily {
		open, _ := strconv.ParseFloat(daily.Open, 64)
		high, _ := strconv.ParseFloat(daily.High, 64)
		low, _ := strconv.ParseFloat(daily.Low, 64)
		closeVal, _ := strconv.ParseFloat(daily.Close, 64)
		volume, _ := strconv.ParseFloat(daily.Volume, 64)

		_, err := a.DB.Exec(
			`INSERT INTO daily_stock_data (symbol, date, open, high, low, close, volume)
				VALUES (?, ?, ?, ?, ?, ?, ?)
				ON DUPLICATE KEY UPDATE
				open=VALUES(open), high=VALUES(high), low=VALUES(low), close=VALUES(close), volume=VALUES(volume)`,
			stocks.MetaData.Symbol, dateStr, open, high, low, closeVal, volume,
		)
		if err != nil {
			log.Errorf("failed to insert data for date %s: %v", dateStr, err)
		}
	}

	return nil
}
