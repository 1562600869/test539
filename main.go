package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"time"
)

type CurrentCondition struct {
	TempC      string `json:"temp_C"`
	FeelsLikeC string `json:"FeelsLikeC"`
	Humidity   string `json:"humidity"`
	WindspeedK string `json:"windspeedKmph"`
	WeatherDesc []struct {
		Value string `json:"value"`
	} `json:"weatherDesc"`
}

type Hourly struct {
	TempC      string `json:"tempC"`
	WeatherDesc []struct {
		Value string `json:"value"`
	} `json:"weatherDesc"`
}

type WeatherDay struct {
	Date        string   `json:"date"`
	MaxtempC    string   `json:"maxtempC"`
	MintempC    string   `json:"mintempC"`
	AvgtempC    string   `json:"avgtempC"`
	Hourly      []Hourly `json:"hourly"`
}

type WeatherData struct {
	CurrentCondition []CurrentCondition `json:"current_condition"`
	Weather          []WeatherDay       `json:"weather"`
	Request          []struct {
		Query string `json:"query"`
	} `json:"request"`
}

func fetchWeather(city string) ([]byte, error) {
	encodedCity := url.QueryEscape(city)
	apiURL := fmt.Sprintf("https://wttr.in/%s?format=j1", encodedCity)

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}

	req.Header.Set("User-Agent", "curl/7.68.0")

	resp, err := client.Do(req)
	if err != nil {
		var netErr net.Error
		if errors.As(err, &netErr) && netErr.Timeout() {
			return nil, errors.New("请求超时，请检查网络连接")
		}
		return nil, fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API返回状态码: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	return body, nil
}

func parseWeather(data []byte) (*WeatherData, error) {
	var wd WeatherData
	if err := json.Unmarshal(data, &wd); err != nil {
		return nil, fmt.Errorf("解析JSON失败: %v", err)
	}
	return &wd, nil
}

func printToday(wd *WeatherData, city string) {
	if len(wd.CurrentCondition) == 0 {
		fmt.Println("无法获取当前天气数据")
		return
	}

	current := wd.CurrentCondition[0]
	weatherDesc := "未知"
	if len(current.WeatherDesc) > 0 {
		weatherDesc = current.WeatherDesc[0].Value
	}

	maxTemp := "N/A"
	minTemp := "N/A"
	if len(wd.Weather) > 0 {
		maxTemp = wd.Weather[0].MaxtempC
		minTemp = wd.Weather[0].MintempC
	}

	fmt.Printf("城市: %s\n", city)
	fmt.Printf("今日天气状况: %s\n", weatherDesc)
	fmt.Printf("温度: 当前%s°C / 最高%s°C / 最低%s°C\n", current.TempC, maxTemp, minTemp)
	fmt.Printf("湿度: %s%%\n", current.Humidity)
	fmt.Printf("风速: %s km/h\n", current.WindspeedK)
}

func printForecast(wd *WeatherData, city string, days int) {
	fmt.Printf("城市: %s | 未来%d天天气预报\n", city, days)

	for i := 0; i < days && i < len(wd.Weather); i++ {
		day := wd.Weather[i]

		weatherDesc := "未知"
		if len(day.Hourly) > 4 {
			midday := day.Hourly[4]
			if len(midday.WeatherDesc) > 0 {
				weatherDesc = midday.WeatherDesc[0].Value
			}
		} else if len(day.Hourly) > 0 {
			if len(day.Hourly[0].WeatherDesc) > 0 {
				weatherDesc = day.Hourly[0].WeatherDesc[0].Value
			}
		}

		fmt.Printf("%s | %s | 最高%s°C / 最低%s°C\n",
			day.Date, weatherDesc, day.MaxtempC, day.MintempC)
	}
}

func main() {
	city := flag.String("city", "", "查询的城市名称")
	days := flag.Int("days", 0, "预报天数")
	format := flag.String("format", "", "输出格式: json")

	flag.Parse()

	if *city == "" {
		fmt.Println("请使用 --city 参数指定城市名称")
		flag.Usage()
		os.Exit(1)
	}

	data, err := fetchWeather(*city)
	if err != nil {
		fmt.Printf("获取天气数据失败: %v\n", err)
		os.Exit(1)
	}

	if *format == "json" {
		var prettyJSON map[string]interface{}
		if err := json.Unmarshal(data, &prettyJSON); err != nil {
			fmt.Println(string(data))
		} else {
			formatted, _ := json.MarshalIndent(prettyJSON, "", "  ")
			fmt.Println(string(formatted))
		}
		return
	}

	wd, err := parseWeather(data)
	if err != nil {
		fmt.Printf("解析天气数据失败: %v\n", err)
		os.Exit(1)
	}

	if *days > 0 {
		printForecast(wd, *city, *days)
	} else {
		printToday(wd, *city)
	}
}
