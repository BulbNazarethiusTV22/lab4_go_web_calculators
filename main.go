package main

import (
	"fmt"
	"html/template"
	"math"
	"net/http"
	"strconv"
	"strings"
)

var tpl = template.Must(template.ParseFiles("templates/index.html"))

type PageData struct {
	Output string
	Error  string
	Active string
	Values map[string]string
}

func parseFloat(v string) (float64, error) {
	v = strings.TrimSpace(strings.ReplaceAll(v, ",", "."))
	return strconv.ParseFloat(v, 64)
}

func render(w http.ResponseWriter, data PageData) {
	if data.Values == nil {
		data.Values = map[string]string{}
	}
	_ = tpl.Execute(w, data)
}

func cableHandler(w http.ResponseWriter, r *http.Request) {
	data := PageData{Active: "cable", Values: map[string]string{}}
	if r.Method != http.MethodPost {
		render(w, data)
		return
	}

	data.Values["current"] = r.FormValue("current")
	data.Values["time"] = r.FormValue("time")
	data.Values["density"] = r.FormValue("density")

	I, err1 := parseFloat(data.Values["current"])
	t, err2 := parseFloat(data.Values["time"])
	J, err3 := parseFloat(data.Values["density"])

	if err1 != nil || err2 != nil || err3 != nil || I <= 0 || t <= 0 || J <= 0 {
		data.Error = "Перевір правильність введення даних."
		render(w, data)
		return
	}

	S := I * math.Sqrt(t) / J
	data.Output = fmt.Sprintf("Рекомендований переріз кабелю:\nS = %.2f мм²", S)
	render(w, data)
}

func busHandler(w http.ResponseWriter, r *http.Request) {
	data := PageData{Active: "bus", Values: map[string]string{}}
	if r.Method != http.MethodPost {
		render(w, data)
		return
	}

	for _, k := range []string{"u", "skz", "snom", "sb"} {
		data.Values[k] = r.FormValue(k)
	}

	U, err1 := parseFloat(data.Values["u"])
	Skz, err2 := parseFloat(data.Values["skz"])
	Snom, err3 := parseFloat(data.Values["snom"])
	Sb, err4 := parseFloat(data.Values["sb"])

	if err1 != nil || err2 != nil || err3 != nil || err4 != nil || U <= 0 || Skz <= 0 || Snom <= 0 || Sb <= 0 {
		data.Error = "Перевір правильність введення даних."
		render(w, data)
		return
	}

	Xc := math.Pow(U, 2) / Skz
	Xt := math.Pow(U, 3) / (100 * Snom)
	X := Xc + Xt
	Ip := U / (math.Sqrt(3) * X)
	Ib := Sb / (math.Sqrt(3) * U)

	data.Output = fmt.Sprintf(`Опір системи:
Xc = %.2f Ом

Опір трансформатора:
Xt = %.2f Ом

Сумарний опір:
X = %.2f Ом

Початкове діюче значення струму трифазного КЗ:
Iп = %.2f кА

Базисний струм:
Iб = %.2f кА`, Xc, Xt, X, Ip, Ib)

	render(w, data)
}

func substationHandler(w http.ResponseWriter, r *http.Request) {
	data := PageData{Active: "substation", Values: map[string]string{}}
	if r.Method != http.MethodPost {
		render(w, data)
		return
	}

	data.Values["voltage"] = r.FormValue("voltage")
	data.Values["power"] = r.FormValue("power")

	U, err1 := parseFloat(data.Values["voltage"])
	Snom, err2 := parseFloat(data.Values["power"])

	if err1 != nil || err2 != nil || U <= 0 || Snom <= 0 {
		data.Error = "Перевір правильність введення даних."
		render(w, data)
		return
	}

	// Алгоритм приведено у відповідність до мобільної версії.
	Xt := 11.1 * math.Pow(U, 2) / (100 * Snom)
	Xsh := Xt + 24.02
	Zsh := math.Sqrt(math.Pow(10.65, 2) + math.Pow(Xsh, 2))

	XshMin := Xt + 65.58
	ZshMin := math.Sqrt(math.Pow(34.88, 2) + math.Pow(XshMin, 2))

	I13 := U * 1000 / (math.Sqrt(3) * Zsh)
	I12 := I13 * math.Sqrt(3) / 2
	I13Min := U * 1000 / (math.Sqrt(3) * ZshMin)
	I12Min := I13Min * math.Sqrt(3) / 2

	k := math.Pow(11.0, 2) / math.Pow(115.0, 2)

	XshNew := Xsh * k
	ZshNew := math.Sqrt(math.Pow(10.65*k, 2) + math.Pow(XshNew, 2))

	XshMinNew := XshMin * k
	ZshMinNew := math.Sqrt(math.Pow(34.88*k, 2) + math.Pow(XshMinNew, 2))

	I23 := 11 * 1000 / (math.Sqrt(3) * ZshNew)
	I22 := I23 * math.Sqrt(3) / 2
	I23Min := 11 * 1000 / (math.Sqrt(3) * ZshMinNew)
	I22Min := I23Min * math.Sqrt(3) / 2

	rSum := 10.65*k + 7.91
	xSum := XshNew + 4.49
	zSum := math.Sqrt(math.Pow(rSum, 2) + math.Pow(xSum, 2))

	rSumMin := 34.88*k + 7.91
	xSumMin := XshMinNew + 4.49
	zSumMin := math.Sqrt(math.Pow(rSumMin, 2) + math.Pow(xSumMin, 2))

	I33 := 11 * 1000 / (math.Sqrt(3) * zSum)
	I32 := I33 * math.Sqrt(3) / 2
	I33Min := 11 * 1000 / (math.Sqrt(3) * zSumMin)
	I32Min := I33Min * math.Sqrt(3) / 2

	data.Output = fmt.Sprintf(`Нормальний режим:
I1-3 = %.2f А
I1-2 = %.2f А
I2-3 = %.2f А
I2-2 = %.2f А
I3-3 = %.2f А
I3-2 = %.2f А

Мінімальний режим:
I1-3 = %.2f А
I1-2 = %.2f А
I2-3 = %.2f А
I2-2 = %.2f А
I3-3 = %.2f А
I3-2 = %.2f А`, I13, I12, I23, I22, I33, I32, I13Min, I12Min, I23Min, I22Min, I33Min, I32Min)

	render(w, data)
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		render(w, PageData{Active: "cable", Values: map[string]string{}})
	})
	http.HandleFunc("/cable", cableHandler)
	http.HandleFunc("/bus", busHandler)
	http.HandleFunc("/substation", substationHandler)

	fmt.Println("Server started at http://localhost:8080")
	_ = http.ListenAndServe(":8080", nil)
}
