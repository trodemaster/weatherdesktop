package assets

import (
	"image"
	"path/filepath"
	"time"
)

// Manager handles asset paths and configurations
type Manager struct {
	AssetsDir   string
	RenderedDir string
	GraphicsDir string
	// CacheDir holds the last good copy of cached scrape targets. Unlike
	// AssetsDir it is not flushed between runs.
	CacheDir string
}

// NewManager creates a new asset manager
func NewManager(workDir string) *Manager {
	return &Manager{
		AssetsDir:   filepath.Join(workDir, "assets"),
		RenderedDir: filepath.Join(workDir, "rendered"),
		GraphicsDir: filepath.Join(workDir, "graphics"),
		CacheDir:    filepath.Join(workDir, "cache"),
	}
}

// ScrapeTarget defines a web scraping target
type ScrapeTarget struct {
	Name       string
	URL        string
	Selector   string
	OutputPath string
	WaitTime   int // milliseconds
	// ClickText, if set, is the exact text of an element to click after
	// navigation and before waiting for Selector (e.g. a tab button).
	ClickText string
	// Viewport overrides the default page viewport when non-zero. Element
	// screenshots of tall content inside scrollable modals get clipped to
	// the viewport, so tall targets need a tall viewport.
	Viewport image.Point
	// DeviceScale renders the page at this device pixel ratio when > 0, so
	// text in canvas charts stays sharp and legible after downscaling.
	DeviceScale float64
	// NWACHours, when > 0, widens the NWAC station chart to the last N hours
	// by rewriting start_date on the page's api.snowobs.com timeseries request
	// (the modal only offers 24h, 7 day or a day-granular date picker).
	NWACHours int
	// CacheFor, when > 0, reuses the last good scrape (kept in CacheDir) for
	// this long instead of scraping again, so slow sites are hit less often.
	CacheFor time.Duration
	// StaleFor, when > 0, is how old a cached copy may be and still stand in
	// when a scrape fails (after its retry). Without it a failed panel is left
	// out of the HUD.
	StaleFor time.Duration
	// Disabled targets are skipped by a full scrape but can still be run
	// explicitly with -target / -scrape-target.
	Disabled bool
}

// DownloadTarget defines an image download target
type DownloadTarget struct {
	Name       string
	URL        string
	OutputPath string
}

// Asset defines an image asset with crop/resize parameters
type Asset struct {
	Name       string
	InputPath  string
	OutputPath string
	CropRect   image.Rectangle
	TargetSize image.Point
}

// CompositeLayer defines a layer in the composite image
type CompositeLayer struct {
	ImagePath string
	Position  image.Point
}

// GetDownloadTargets returns all download targets
func (m *Manager) GetDownloadTargets() []DownloadTarget {
	return []DownloadTarget{
		{
			Name:       "Stevens Pass Jupiter",
			URL:        "https://streamer8.brownrice.com/cam-images/stevenspassjupiter.jpg",
			OutputPath: filepath.Join(m.AssetsDir, "stevenspassjupiter.jpg"),
		},
		{
			Name:       "Stevens Pass Skyline",
			URL:        "https://streamer8.brownrice.com/cam-images/stevenspassskyline.jpg",
			OutputPath: filepath.Join(m.AssetsDir, "stevenspassskyline.jpg"),
		},
		{
			Name:       "Stevens Pass School",
			URL:        "https://streamer3.brownrice.com/cam-images/stevenspassschool.jpg",
			OutputPath: filepath.Join(m.AssetsDir, "stevenspassschool.jpg"),
		},
		{
			Name:       "WSDOT E Stevens Summit",
			URL:        "https://images.wsdot.wa.gov/nc/002vc06458.jpg",
			OutputPath: filepath.Join(m.AssetsDir, "wsdot_e_stevens_summit.jpg"),
		},
		{
			Name:       "GOES18 North Pacific",
			URL:        "https://cdn.star.nesdis.noaa.gov/GOES18/ABI/SECTOR/np/GEOCOLOR/latest.jpg",
			OutputPath: filepath.Join(m.AssetsDir, "GOES18_north_pacific.jpg"),
		},
		{
			Name:       "WSDOT W Stevens",
			URL:        "https://images.wsdot.wa.gov/nc/002vc06190.jpg",
			OutputPath: filepath.Join(m.AssetsDir, "wsdot_w_stevens.jpg"),
		},
		{
			Name:       "WSDOT US2 Skykomish",
			URL:        "https://images.wsdot.wa.gov/nw/002vc04558.jpg",
			OutputPath: filepath.Join(m.AssetsDir, "wsdot_us2_skykomish.jpg"),
		},
		{
			Name:       "WSDOT Big Windy",
			URL:        "https://images.wsdot.wa.gov/nc/002vc06300.jpg",
			OutputPath: filepath.Join(m.AssetsDir, "wsdot_big_windy.jpg"),
		},
		{
			Name:       "Stevens Pass Snow Stake",
			URL:        "https://streamer8.brownrice.com/cam-images/stevenspasssnowstake.jpg",
			OutputPath: filepath.Join(m.AssetsDir, "stevenspasssnowstake.jpg"),
		},
		{
			Name:       "Stevens Pass Courtyard",
			URL:        "https://player.brownrice.com/snapshot/stevenspasscourtyard",
			OutputPath: filepath.Join(m.AssetsDir, "stevenspasscourtyard.jpg"),
		},
		{
			Name:       "WSDOT Stevens Pass",
			URL:        "https://images.wsdot.wa.gov/nc/002vc06430.jpg",
			OutputPath: filepath.Join(m.AssetsDir, "wsdot_stevens_pass.jpg"),
		},
	}
}

// GetScrapeTargets returns all web scraping targets
func (m *Manager) GetScrapeTargets() []ScrapeTarget {
	return []ScrapeTarget{
		{
			Name:       "Weather.gov Hourly Forecast",
			URL:        "https://forecast.weather.gov/MapClick.php?lat=47.7456&lon=-121.0892&unit=0&lg=english&FcstType=graphical",
			Selector:   "img[src*=\"meteograms/Plotter.php\"]",
			OutputPath: filepath.Join(m.AssetsDir, "weather_gov_hourly_forecast.png"),
			WaitTime:   5000,
		},
		{
			Name:       "Weather.gov Extended Forecast",
			URL:        "https://forecast.weather.gov/MapClick.php?lat=47.7456&lon=-121.0892",
			Selector:   "#seven-day-forecast",
			OutputPath: filepath.Join(m.AssetsDir, "weather_gov_extended_forecast.png"),
			WaitTime:   1000,
		},
		// NWAC station charts: a narrow viewport at 2x keeps Vega's fixed-size
		// labels large relative to the chart once it's scaled into the HUD.
		{
			Name:        "NWAC Tye Mill",
			URL:         "https://nwac.us/weather/stations/map#/station-table/18",
			Selector:    "#nac-station-timeseries-chart",
			ClickText:   "Graphs",
			Viewport:    image.Point{X: 560, Y: 2600},
			DeviceScale: 2,
			NWACHours:   48,
			CacheFor:    time.Hour,
			StaleFor:    6 * time.Hour,
			OutputPath:  filepath.Join(m.AssetsDir, "nwac_tye_mill.png"),
			WaitTime:    15000,
		},
		{
			Name:        "NWAC Brooks",
			URL:         "https://nwac.us/weather/stations/map#/station-table/50",
			Selector:    "#nac-station-timeseries-chart",
			ClickText:   "Graphs",
			Viewport:    image.Point{X: 560, Y: 2600},
			DeviceScale: 2,
			NWACHours:   48,
			CacheFor:    time.Hour,
			StaleFor:    6 * time.Hour,
			OutputPath:  filepath.Join(m.AssetsDir, "nwac_brooks.png"),
			WaitTime:    15000,
		},
		{
			// Disabled until NWAC starts daily winter forecasts; the danger
			// graphic doesn't exist off-season. Re-check the selector then.
			Name:       "NWAC Avalanche Forecast",
			URL:        "https://nwac.us/forecasts/avalanche/stevens-pass",
			Selector:   "#nac-forecast-container",
			OutputPath: filepath.Join(m.AssetsDir, "nwac_stevens_avalanche_forcast.png"),
			WaitTime:   15000,
			Disabled:   true,
		},
		{
			// Disabled until NWAC starts daily winter forecasts.
			Name:       "NWAC Avalanche Forecast Map",
			URL:        "https://nwac.us",
			Selector:   "#nac-danger-map-widget",
			OutputPath: filepath.Join(m.AssetsDir, "nwac_avalanche_forcast.png"),
			WaitTime:   15000,
			Disabled:   true,
		},
	}
}

// GetWSDOTHTMLTarget returns the WSDOT pass status HTML extraction target
func (m *Manager) GetWSDOTHTMLTarget() ScrapeTarget {
	return ScrapeTarget{
		Name:       "WSDOT Stevens Pass Status",
		URL:        "https://wsdot.com/travel/real-time/mountainpasses/stevens",
		Selector:   ".full-width.column-container.mountain-pass .column-1",
		OutputPath: filepath.Join(m.AssetsDir, "wsdot_stevens_pass.html"),
		WaitTime:   10000, // 10 seconds for Vue.js page to fully render
	}
}

// GetCropAssets returns all assets that need cropping and resizing
func (m *Manager) GetCropAssets() []Asset {
	return []Asset{
		{
			Name:       "Background Satellite",
			InputPath:  filepath.Join(m.AssetsDir, "GOES18_north_pacific.jpg"),
			OutputPath: filepath.Join(m.AssetsDir, "background_s.jpg"),
			CropRect:   image.Rect(0, 0, 7200, 4050),
			TargetSize: image.Point{X: 3840, Y: 2160},
		},
		{
			Name:       "NWAC Avalanche Forecast Map",
			InputPath:  filepath.Join(m.AssetsDir, "nwac_avalanche_forcast.png"),
			OutputPath: filepath.Join(m.AssetsDir, "nwac_avalanche_forcast_s.jpg"),
			CropRect:   image.Rect(65, 110, 465, 630),
			TargetSize: image.Point{X: 400, Y: 520},
		},
		// NWAC station charts (scraped at 2x, 1112px wide) are a vertical stack
		// of ~448px Vega panels. Each crop pulls one panel; offsets come from the
		// panel x-axis lines (+38px for tick labels) and shift if NWAC adds or
		// removes a sensor at the station.
		{
			Name:       "NWAC Tye Mill Temp", // Air Temperature panel
			InputPath:  filepath.Join(m.AssetsDir, "nwac_tye_mill.png"),
			OutputPath: filepath.Join(m.AssetsDir, "nwac_tye_mill_temp_s.jpg"),
			CropRect:   image.Rect(0, 0, 1112, 461),
			TargetSize: image.Point{X: 855, Y: 354},
		},
		{
			Name:       "NWAC Tye Mill Wind", // Wind Speed + direction panel
			InputPath:  filepath.Join(m.AssetsDir, "nwac_tye_mill.png"),
			OutputPath: filepath.Join(m.AssetsDir, "nwac_tye_mill_wind_s.jpg"),
			CropRect:   image.Rect(0, 908, 1112, 1348),
			TargetSize: image.Point{X: 855, Y: 338},
		},
		{
			Name:       "NWAC Brooks Snow Depth", // Snow Depth panel
			InputPath:  filepath.Join(m.AssetsDir, "nwac_brooks.png"),
			OutputPath: filepath.Join(m.AssetsDir, "nwac_brooks_snowdepth_s.jpg"),
			CropRect:   image.Rect(0, 2264, 1112, 2722),
			TargetSize: image.Point{X: 855, Y: 352},
		},
		{
			Name:       "Stevens Pass Courtyard",
			InputPath:  filepath.Join(m.AssetsDir, "stevenspasscourtyard.jpg"),
			OutputPath: filepath.Join(m.AssetsDir, "stevenspasscourtyard_s.jpg"),
			CropRect:   image.Rect(0, 0, 1920, 1080),
			TargetSize: image.Point{X: 680, Y: 382},
		},
		{
			Name:       "Stevens Pass Snow Stake",
			InputPath:  filepath.Join(m.AssetsDir, "stevenspasssnowstake.jpg"),
			OutputPath: filepath.Join(m.AssetsDir, "stevenspasssnowstake_s.jpg"),
			CropRect:   image.Rect(0, 0, 1920, 1080),
			TargetSize: image.Point{X: 680, Y: 382},
		},
		{
			Name:       "Weather.gov Extended Forecast",
			InputPath:  filepath.Join(m.AssetsDir, "weather_gov_extended_forecast.png"),
			OutputPath: filepath.Join(m.AssetsDir, "weather_gov_extended_forecast_s.jpg"),
			CropRect:   image.Rect(0, 100, 1146, 400),
			TargetSize: image.Point{X: 1146, Y: 300},
		},
		{
			Name:       "Weather.gov Hourly Forecast",
			InputPath:  filepath.Join(m.AssetsDir, "weather_gov_hourly_forecast.png"),
			OutputPath: filepath.Join(m.AssetsDir, "weather_gov_hourly_forecast_s.jpg"),
			CropRect:   image.Rect(0, 0, 800, 871),
			TargetSize: image.Point{X: 855, Y: 930},
		},
		{
			Name:       "WSDOT Stevens Pass (Big)",
			InputPath:  filepath.Join(m.AssetsDir, "wsdot_stevens_pass.jpg"),
			OutputPath: filepath.Join(m.AssetsDir, "wsdot_stevens_pass_b.jpg"),
			CropRect:   image.Rect(0, 0, 400, 225),
			TargetSize: image.Point{X: 400, Y: 225},
		},
		{
			Name:       "Stevens Pass Jupiter (Scaled)",
			InputPath:  filepath.Join(m.AssetsDir, "stevenspassjupiter.jpg"),
			OutputPath: filepath.Join(m.AssetsDir, "stevenspassjupiter_s.jpg"),
			CropRect:   image.Rect(0, 0, 1280, 720),
			TargetSize: image.Point{X: 1075, Y: 605},
		},
		{
			Name:       "Stevens Pass Skyline (Scaled)",
			InputPath:  filepath.Join(m.AssetsDir, "stevenspassskyline.jpg"),
			OutputPath: filepath.Join(m.AssetsDir, "stevenspassskyline_s.jpg"),
			CropRect:   image.Rect(0, 0, 1280, 720),
			TargetSize: image.Point{X: 1075, Y: 605},
		},
		{
			Name:       "Stevens Pass School (Scaled)",
			InputPath:  filepath.Join(m.AssetsDir, "stevenspassschool.jpg"),
			OutputPath: filepath.Join(m.AssetsDir, "stevenspassschool_s.jpg"),
			CropRect:   image.Rect(0, 0, 1280, 720),
			TargetSize: image.Point{X: 1075, Y: 605},
		},
	}
}

// GetCompositeLayout returns the composite layer layout
// Matches lines 247-263 of the bash script
func (m *Manager) GetCompositeLayout() []CompositeLayer {
	return []CompositeLayer{
		{ImagePath: filepath.Join(m.AssetsDir, "background_s.jpg"), Position: image.Point{X: 0, Y: 0}},
		{ImagePath: filepath.Join(m.AssetsDir, "weather_gov_hourly_forecast_s.jpg"), Position: image.Point{X: 20, Y: 1130}},
		{ImagePath: filepath.Join(m.AssetsDir, "weather_gov_extended_forecast_s.jpg"), Position: image.Point{X: 2680, Y: 1810}},
		{ImagePath: filepath.Join(m.AssetsDir, "nwac_avalanche_forcast_s.jpg"), Position: image.Point{X: 3420, Y: 420}},
		{ImagePath: filepath.Join(m.AssetsDir, "nwac_tye_mill_temp_s.jpg"), Position: image.Point{X: 20, Y: 20}},
		{ImagePath: filepath.Join(m.AssetsDir, "nwac_tye_mill_wind_s.jpg"), Position: image.Point{X: 20, Y: 384}},
		{ImagePath: filepath.Join(m.AssetsDir, "nwac_brooks_snowdepth_s.jpg"), Position: image.Point{X: 20, Y: 732}},
		{ImagePath: filepath.Join(m.AssetsDir, "wsdot_us2_skykomish.jpg"), Position: image.Point{X: 900, Y: 20}},
		{ImagePath: filepath.Join(m.AssetsDir, "wsdot_w_stevens.jpg"), Position: image.Point{X: 1250, Y: 20}},
		{ImagePath: filepath.Join(m.AssetsDir, "wsdot_big_windy.jpg"), Position: image.Point{X: 1600, Y: 20}},
		{ImagePath: filepath.Join(m.AssetsDir, "wsdot_stevens_pass_b.jpg"), Position: image.Point{X: 1950, Y: 20}},
		{ImagePath: filepath.Join(m.AssetsDir, "wsdot_e_stevens_summit.jpg"), Position: image.Point{X: 2360, Y: 20}},
		{ImagePath: filepath.Join(m.AssetsDir, "stevenspassjupiter_s.jpg"), Position: image.Point{X: 905, Y: 285}},
		{ImagePath: filepath.Join(m.AssetsDir, "stevenspassskyline_s.jpg"), Position: image.Point{X: 905, Y: 920}},
		{ImagePath: filepath.Join(m.AssetsDir, "stevenspassschool_s.jpg"), Position: image.Point{X: 905, Y: 1555}},
		{ImagePath: filepath.Join(m.AssetsDir, "stevenspasssnowstake_s.jpg"), Position: image.Point{X: 2010, Y: 285}},
		{ImagePath: filepath.Join(m.AssetsDir, "stevenspasscourtyard_s.jpg"), Position: image.Point{X: 2010, Y: 697}},
		{ImagePath: filepath.Join(m.AssetsDir, "pass_conditions.png"), Position: image.Point{X: 3050, Y: 420}},
		{ImagePath: filepath.Join(m.AssetsDir, "nwac_stevens_avalanche_forcast.png"), Position: image.Point{X: 3100, Y: 60}},
	}
}

// GetPassConditionsImagePath returns the path for the pass conditions overlay
func (m *Manager) GetPassConditionsImagePath() string {
	return filepath.Join(m.AssetsDir, "pass_conditions.png")
}

// GetPassStatusGraphicPath returns the path to the graphic based on pass status
// Returns the appropriate graphic file based on east/west closure status:
// - hw2_open.png = not closed
// - hw2_closed.png = both directions closed
// - hw2_closed_w.png = only west closed
// - hw2_closed_e.png = only east closed
func (m *Manager) GetPassStatusGraphicPath(eastClosed, westClosed bool) string {
	var graphicName string

	if eastClosed && westClosed {
		graphicName = "hw2_closed.png"
	} else if eastClosed {
		graphicName = "hw2_closed_e.png"
	} else if westClosed {
		graphicName = "hw2_closed_w.png"
	} else {
		graphicName = "hw2_open.png"
	}

	return filepath.Join(m.GraphicsDir, graphicName)
}
