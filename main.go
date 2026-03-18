package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
)

var users = make(map[string]string)

func main() {
	loadUsers()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Получаем имя пользователя из куки
		username := ""
		if cookie, err := r.Cookie("user"); err == nil && cookie.Value != "" {
			if _, exists := users[cookie.Value]; exists {
				username = cookie.Value
			}
		}

		// Читаем HTML файл
		content, err := os.ReadFile("static/pages/DespaMain.html")
		if err != nil {
			http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
			return
		}

		// Простая замена для отображения статуса
		html := string(content)

		// Заменяем плейсхолдер для имени пользователя
		if username != "" {
			html = strings.Replace(html, "Имя Фамилия", username, -1)
			// Также заменяем ссылки на профиль
			html = strings.Replace(html, "href=\"/login\"", "href=\"/profile\"", -1)
			html = strings.Replace(html, ">Войти<", ">Профиль<", -1)
			html = strings.Replace(html, "href=\"/register\"", "href=\"/logout\"", -1)
			html = strings.Replace(html, ">Регистрация<", ">Выйти<", -1)
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(html))
	})

	// Статические файлы
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// API маршруты
	http.HandleFunc("/register", registerHandler)
	http.HandleFunc("/login", loginHandler)
	http.HandleFunc("/profile", profileHandler)
	http.HandleFunc("/logout", logoutHandler)

	// Красивые URL для других страниц
	http.HandleFunc("/catalog", servePage("DespaCatalog.html"))
	http.HandleFunc("/brands", servePage("DespaBrands.html"))
	http.HandleFunc("/about", servePage("Despals.html"))
	http.HandleFunc("/cart", servePage("DespaCart.html"))

	// Обработчики для страниц профиля
	http.HandleFunc("/pages/DespaProfile.html", profileHandler)
	http.HandleFunc("/pages/DespaProfileDN.html", profilePageHandler("DespaProfileDN.html"))
	http.HandleFunc("/pages/DespaProfileSP.html", profilePageHandler("DespaProfileSP.html"))
	http.HandleFunc("/pages/DespaProfileV.html", profilePageHandler("DespaProfileV.html"))

	fmt.Println("Сервер запущен: http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

// Функция для отдачи страниц с проверкой авторизации
func servePage(filename string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username := ""
		if cookie, err := r.Cookie("user"); err == nil && cookie.Value != "" {
			if _, exists := users[cookie.Value]; exists {
				username = cookie.Value
			}
		}

		content, err := os.ReadFile("static/pages/" + filename)
		if err != nil {
			http.Error(w, "Страница не найдена", http.StatusNotFound)
			return
		}

		html := string(content)

		// Обновляем навигацию в зависимости от авторизации
		if username != "" {
			html = strings.Replace(html, "Имя Фамилия", username, -1)
			html = strings.Replace(html, "href=\"/login\"", "href=\"/profile\"", -1)
			html = strings.Replace(html, ">Войти<", ">Профиль<", -1)
			html = strings.Replace(html, ">Регистрация<", ">Выйти<", -1)
			html = strings.Replace(html, "href=\"/register\"", "href=\"/logout\"", -1)
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(html))
	}
}

// Функция для страниц профиля
func profilePageHandler(filename string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("user")
		if err != nil || cookie.Value == "" {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		username := cookie.Value

		// Проверяем, существует ли пользователь
		if _, exists := users[username]; !exists {
			// Удаляем невалидную куку
			http.SetCookie(w, &http.Cookie{
				Name:   "user",
				Value:  "",
				Path:   "/",
				MaxAge: -1,
			})
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		content, err := os.ReadFile("static/pages/" + filename)
		if err != nil {
			http.Error(w, "Страница не найдена", http.StatusNotFound)
			return
		}

		// Заменяем "Имя Фамилия" на реальное имя
		html := string(content)
		html = strings.Replace(html, "Имя Фамилия", username, -1)

		// Обновляем ссылки навигации
		html = strings.Replace(html, "href=\"/static/pages/login.html\"", "href=\"/profile\"", -1)
		html = strings.Replace(html, ">Войти<", ">Профиль<", -1)

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(html))
	}
}

// --------------------- Handlers ---------------------

func registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.ServeFile(w, r, "static/pages/register.html")
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")
	password2 := r.FormValue("password2")

	if username == "" || password == "" || password2 == "" {
		// Лучше редирект с ошибкой
		http.Redirect(w, r, "/register?error="+url.QueryEscape("Заполните все поля"), http.StatusSeeOther)
		return
	}

	if password != password2 {
		http.Redirect(w, r, "/register?error="+url.QueryEscape("Пароли не совпадают"), http.StatusSeeOther)
		return
	}

	// Проверяем, не существует ли уже пользователь
	if _, exists := users[username]; exists {
		http.Redirect(w, r, "/register?error="+url.QueryEscape("Пользователь с таким именем уже существует"), http.StatusSeeOther)
		return
	}

	users[username] = password
	saveUsers()

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.ServeFile(w, r, "static/pages/login.html")
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")
	remember := r.FormValue("remember")

	// Проверяем логин и пароль
	storedPassword, exists := users[username]
	if !exists || storedPassword != password {
		http.Redirect(w, r, "/login?error="+url.QueryEscape("Неверный логин или пароль"), http.StatusSeeOther)
		return
	}

	maxAge := 0
	if remember == "true" {
		maxAge = 60 * 60 * 24 * 30 // 30 дней
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "user",
		Value:    username,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	http.Redirect(w, r, "/profile", http.StatusSeeOther)
}

func profileHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("user")
	if err != nil || cookie.Value == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	username := cookie.Value

	// Проверяем, существует ли пользователь
	if _, exists := users[username]; !exists {
		// Удаляем невалидную куку
		http.SetCookie(w, &http.Cookie{
			Name:   "user",
			Value:  "",
			Path:   "/",
			MaxAge: -1,
		})
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	content, err := os.ReadFile("static/pages/DespaProfile.html")
	if err != nil {
		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
		return
	}

	// Заменяем "Имя Фамилия" на реальное имя
	html := string(content)
	html = strings.Replace(html, "Имя Фамилия", username, -1)

	// Обновляем ссылки навигации
	html = strings.Replace(html, "href=\"/static/pages/login.html\"", "href=\"/profile\"", -1)
	html = strings.Replace(html, ">Войти<", ">Профиль<", -1)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}

func logoutHandler(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:   "user",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// --------------------- Users save/load ---------------------

func saveUsers() {
	file, err := os.Create("users.json")
	if err != nil {
		fmt.Printf("Ошибка сохранения пользователей: %v\n", err)
		return
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(users); err != nil {
		fmt.Printf("Ошибка кодирования пользователей: %v\n", err)
	}
}

func loadUsers() {
	file, err := os.Open("users.json")
	if err != nil {
		// Файл может не существовать при первом запуске
		fmt.Println("Файл users.json не найден, будет создан новый")
		return
	}
	defer file.Close()

	if err := json.NewDecoder(file).Decode(&users); err != nil {
		fmt.Printf("Ошибка загрузки пользователей: %v\n", err)
	}
}
