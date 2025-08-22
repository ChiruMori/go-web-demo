package db

type (
	// 从视图中查询
	// SELECT
	// cast( `soil`.`create_time` AS date ) AS `d`,
	// avg( `soil`.`soiltemperature` ) AS `st`,
	// avg( `soil`.`soil5cm_humidity` ) AS `sh`,
	// avg( `soil`.`soilconductivity` ) AS `sc`,
	// avg( `soil`.`soilsalinity` ) AS `ss`,
	// avg( `soil`.`soilmoisture` ) AS `sm`,
	// avg( `soil`.`soilph` ) AS `ph`
	// FROM
	// `soil`
	// GROUP BY
	// cast( `soil`.`create_time` AS date )
	// ORDER BY
	// cast( `soil`.`create_time` AS date ) DESC
	SoilModel struct {
		D  string  `json:"date"`
		St float64 `json:"temperature"`
		Sh float64 `json:"humidity"`
		Sc float64 `json:"conductivity"`
		Ss float64 `json:"salinity"`
		Sm float64 `json:"moisture"`
		Ph float64 `json:"ph"`
	}
	//SELECT
	// cast( `weather`.`create_time` AS date ) AS `d`,
	// avg( `weather`.`atmosphere` ) AS `atm`,
	// avg( `weather`.`co2value` ) AS `co2`,
	// avg( `weather`.`humidity` ) AS `hum`,
	// avg( `weather`.`windspeed` ) AS `ws`,
	// avg( `weather`.`lightlux` ) AS `lgt`,
	// avg( `weather`.`winddirection` ) AS `wd`,
	// avg( `weather`.`temperature` ) AS `tp`,
	// avg( `weather`.`rainfall` ) AS `rain`
	// FROM
	// `weather`
	// GROUP BY
	// cast( `weather`.`create_time` AS date )
	// ORDER BY
	// cast( `weather`.`create_time` AS date ) DESC
	WeatherData struct {
		D    string  `json:"date"`
		Atm  float64 `json:"atmosphere"`
		Co2  float64 `json:"co2"`
		Hum  float64 `json:"humidity"`
		Ws   float64 `json:"wind_speed"`
		Lgt  float64 `json:"light_lux"`
		Wd   float64 `json:"wind_direction"`
		Tp   float64 `json:"temperature"`
		Rain float64 `json:"rainfall"`
	}
)
