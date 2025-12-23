package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// Product structure matching DummyJSON
type Product struct {
	ID                   int      `json:"id"`
	Title                string   `json:"title"`
	Description          string   `json:"description"`
	Category             string   `json:"category"`
	Price                float64  `json:"price"`
	DiscountPercentage   float64  `json:"discountPercentage"`
	Rating               float64  `json:"rating"`
	Stock                int      `json:"stock"`
	Tags                 []string `json:"tags"`
	Brand                string   `json:"brand"`
	SKU                  string   `json:"sku"`
	Weight               int      `json:"weight"`
	AvailabilityStatus   string   `json:"availabilityStatus"`
	ReturnPolicy         string   `json:"returnPolicy"`
	MinimumOrderQuantity int      `json:"minimumOrderQuantity"`
	Thumbnail            string   `json:"thumbnail"`
	Images               []string `json:"images"`
}

// User structure matching DummyJSON
type User struct {
	ID        int    `json:"id"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Age       int    `json:"age"`
	Gender    string `json:"gender"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	Username  string `json:"username"`
	Password  string `json:"password"`
	BirthDate string `json:"birthDate"`
	Image     string `json:"image"`
	Role      string `json:"role"`
}

// Post structure matching DummyJSON
type Post struct {
	ID        int      `json:"id"`
	Title     string   `json:"title"`
	Body      string   `json:"body"`
	Tags      []string `json:"tags"`
	UserID    int      `json:"userId"`
	Views     int      `json:"views"`
	Reactions struct {
		Likes    int `json:"likes"`
		Dislikes int `json:"dislikes"`
	} `json:"reactions"`
}

// Todo structure matching DummyJSON
type Todo struct {
	ID        int    `json:"id"`
	Todo      string `json:"todo"`
	Completed bool   `json:"completed"`
	UserID    int    `json:"userId"`
}

// Response wrapper for paginated results
type Response struct {
	Data  interface{} `json:"products,omitempty"`
	Users interface{} `json:"users,omitempty"`
	Posts interface{} `json:"posts,omitempty"`
	Todos interface{} `json:"todos,omitempty"`
	Total int         `json:"total"`
	Skip  int         `json:"skip"`
	Limit int         `json:"limit"`
}

// Sample data
var products = []Product{
	{ID: 1, Title: "iPhone 15", Description: "Latest iPhone with advanced features", Category: "smartphones", Price: 999.99, DiscountPercentage: 5.0, Rating: 4.5, Stock: 50, Tags: []string{"smartphones", "apple"}, Brand: "Apple", SKU: "APL-IPH-15", Weight: 200, AvailabilityStatus: "In Stock", ReturnPolicy: "30 days return", MinimumOrderQuantity: 1, Thumbnail: "https://example.com/iphone15.jpg", Images: []string{"https://example.com/iphone15-1.jpg"}},
	{ID: 2, Title: "Samsung Galaxy S24", Description: "Flagship Android smartphone", Category: "smartphones", Price: 899.99, DiscountPercentage: 10.0, Rating: 4.3, Stock: 30, Tags: []string{"smartphones", "samsung"}, Brand: "Samsung", SKU: "SAM-GAL-S24", Weight: 180, AvailabilityStatus: "In Stock", ReturnPolicy: "30 days return", MinimumOrderQuantity: 1, Thumbnail: "https://example.com/galaxy-s24.jpg", Images: []string{"https://example.com/galaxy-s24-1.jpg"}},
	{ID: 3, Title: "MacBook Pro", Description: "Professional laptop for developers", Category: "laptops", Price: 1999.99, DiscountPercentage: 0.0, Rating: 4.8, Stock: 20, Tags: []string{"laptops", "apple"}, Brand: "Apple", SKU: "APL-MBP-16", Weight: 2000, AvailabilityStatus: "In Stock", ReturnPolicy: "14 days return", MinimumOrderQuantity: 1, Thumbnail: "https://example.com/macbook-pro.jpg", Images: []string{"https://example.com/macbook-pro-1.jpg"}},
}

var users = []User{
	{ID: 1, FirstName: "John", LastName: "Doe", Age: 30, Gender: "male", Email: "john.doe@example.com", Phone: "+1-555-0123", Username: "johndoe", Password: "password123", BirthDate: "1994-01-15", Image: "https://example.com/john.jpg", Role: "admin"},
	{ID: 2, FirstName: "Jane", LastName: "Smith", Age: 25, Gender: "female", Email: "jane.smith@example.com", Phone: "+1-555-0124", Username: "janesmith", Password: "password456", BirthDate: "1999-03-22", Image: "https://example.com/jane.jpg", Role: "user"},
	{ID: 3, FirstName: "Bob", LastName: "Johnson", Age: 35, Gender: "male", Email: "bob.johnson@example.com", Phone: "+1-555-0125", Username: "bobjohnson", Password: "password789", BirthDate: "1989-07-10", Image: "https://example.com/bob.jpg", Role: "user"},
}

var posts = []Post{
	{ID: 1, Title: "Getting Started with Go", Body: "Go is a programming language developed by Google. It's fast, simple, and reliable.", Tags: []string{"programming", "go", "tutorial"}, UserID: 1, Views: 1250, Reactions: struct {
		Likes    int `json:"likes"`
		Dislikes int `json:"dislikes"`
	}{Likes: 45, Dislikes: 2}},
	{ID: 2, Title: "REST API Best Practices", Body: "When building REST APIs, it's important to follow certain conventions and best practices.", Tags: []string{"api", "rest", "web"}, UserID: 2, Views: 890, Reactions: struct {
		Likes    int `json:"likes"`
		Dislikes int `json:"dislikes"`
	}{Likes: 32, Dislikes: 1}},
	{ID: 3, Title: "Docker for Beginners", Body: "Docker is a containerization platform that makes it easy to deploy applications.", Tags: []string{"docker", "containers", "devops"}, UserID: 1, Views: 2100, Reactions: struct {
		Likes    int `json:"likes"`
		Dislikes int `json:"dislikes"`
	}{Likes: 78, Dislikes: 5}},
}

var todos = []Todo{
	{ID: 1, Todo: "Learn Go programming", Completed: false, UserID: 1},
	{ID: 2, Todo: "Build a REST API", Completed: true, UserID: 1},
	{ID: 3, Todo: "Write unit tests", Completed: false, UserID: 2},
	{ID: 4, Todo: "Deploy to production", Completed: false, UserID: 2},
	{ID: 5, Todo: "Update documentation", Completed: true, UserID: 3},
}

func main() {
	fmt.Println("DummyJSON Mock API Started!")

	r := gin.Default()

	// CORS middleware
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// Test endpoint
	r.GET("/test", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"method": c.Request.Method,
		})
	})

	// Products endpoints
	r.GET("/products", getProducts)
	r.GET("/products/:id", getProduct)
	r.GET("/products/search", searchProducts)
	r.GET("/products/categories", getProductCategories)
	r.GET("/products/category/:category", getProductsByCategory)

	// Users endpoints
	r.GET("/users", getUsers)
	r.GET("/users/:id", getUser)
	r.GET("/users/search", searchUsers)

	// Posts endpoints
	r.GET("/posts", getPosts)
	r.GET("/posts/:id", getPost)
	r.GET("/posts/search", searchPosts)
	r.GET("/posts/user/:userId", getPostsByUser)

	// Todos endpoints
	r.GET("/todos", getTodos)
	r.GET("/todos/:id", getTodo)
	r.GET("/todos/random", getRandomTodo)
	r.GET("/todos/user/:userId", getTodosByUser)

	// IP endpoint
	r.GET("/ip", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"ip":        c.ClientIP(),
			"userAgent": c.GetHeader("User-Agent"),
		})
	})

	fmt.Println("Server running on :8080")
	fmt.Println("Available endpoints:")
	fmt.Println("  GET /test")
	fmt.Println("  GET /products")
	fmt.Println("  GET /products/:id")
	fmt.Println("  GET /products/search?q=query")
	fmt.Println("  GET /products/categories")
	fmt.Println("  GET /products/category/:category")
	fmt.Println("  GET /users")
	fmt.Println("  GET /users/:id")
	fmt.Println("  GET /users/search?q=query")
	fmt.Println("  GET /posts")
	fmt.Println("  GET /posts/:id")
	fmt.Println("  GET /posts/search?q=query")
	fmt.Println("  GET /posts/user/:userId")
	fmt.Println("  GET /todos")
	fmt.Println("  GET /todos/:id")
	fmt.Println("  GET /todos/random")
	fmt.Println("  GET /todos/user/:userId")
	fmt.Println("  GET /ip")

	r.Run(":8080")
}

// Helper function to parse pagination params
func getPaginationParams(c *gin.Context) (int, int) {
	limit := 30 // default limit
	skip := 0   // default skip

	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil {
			limit = parsed
		}
	}

	if s := c.Query("skip"); s != "" {
		if parsed, err := strconv.Atoi(s); err == nil {
			skip = parsed
		}
	}

	return limit, skip
}

// Helper function to apply delay if specified
func applyDelay(c *gin.Context) {
	if delayStr := c.Query("delay"); delayStr != "" {
		if delay, err := strconv.Atoi(delayStr); err == nil && delay > 0 && delay <= 5000 {
			time.Sleep(time.Duration(delay) * time.Millisecond)
		}
	}
}

// Products endpoints
func getProducts(c *gin.Context) {
	applyDelay(c)
	limit, skip := getPaginationParams(c)

	// Apply pagination
	end := skip + limit
	if end > len(products) {
		end = len(products)
	}
	if skip > len(products) {
		skip = len(products)
	}

	result := products[skip:end]

	c.JSON(http.StatusOK, gin.H{
		"products": result,
		"total":    len(products),
		"skip":     skip,
		"limit":    limit,
	})
}

func getProduct(c *gin.Context) {
	applyDelay(c)
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid product ID"})
		return
	}

	for _, product := range products {
		if product.ID == id {
			c.JSON(http.StatusOK, product)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"message": "Product not found"})
}

func searchProducts(c *gin.Context) {
	applyDelay(c)
	query := strings.ToLower(c.Query("q"))
	limit, skip := getPaginationParams(c)

	var filtered []Product
	for _, product := range products {
		if strings.Contains(strings.ToLower(product.Title), query) ||
			strings.Contains(strings.ToLower(product.Description), query) ||
			strings.Contains(strings.ToLower(product.Category), query) {
			filtered = append(filtered, product)
		}
	}

	// Apply pagination
	end := skip + limit
	if end > len(filtered) {
		end = len(filtered)
	}
	if skip > len(filtered) {
		skip = len(filtered)
	}

	result := filtered[skip:end]

	c.JSON(http.StatusOK, gin.H{
		"products": result,
		"total":    len(filtered),
		"skip":     skip,
		"limit":    limit,
	})
}

func getProductCategories(c *gin.Context) {
	applyDelay(c)
	categories := make(map[string]bool)
	for _, product := range products {
		categories[product.Category] = true
	}

	var result []string
	for category := range categories {
		result = append(result, category)
	}

	c.JSON(http.StatusOK, result)
}

func getProductsByCategory(c *gin.Context) {
	applyDelay(c)
	category := c.Param("category")
	limit, skip := getPaginationParams(c)

	var filtered []Product
	for _, product := range products {
		if strings.EqualFold(product.Category, category) {
			filtered = append(filtered, product)
		}
	}

	// Apply pagination
	end := skip + limit
	if end > len(filtered) {
		end = len(filtered)
	}
	if skip > len(filtered) {
		skip = len(filtered)
	}

	result := filtered[skip:end]

	c.JSON(http.StatusOK, gin.H{
		"products": result,
		"total":    len(filtered),
		"skip":     skip,
		"limit":    limit,
	})
}

// Users endpoints
func getUsers(c *gin.Context) {
	applyDelay(c)
	limit, skip := getPaginationParams(c)

	// Apply pagination
	end := skip + limit
	if end > len(users) {
		end = len(users)
	}
	if skip > len(users) {
		skip = len(users)
	}

	result := users[skip:end]

	c.JSON(http.StatusOK, gin.H{
		"users": result,
		"total": len(users),
		"skip":  skip,
		"limit": limit,
	})
}

func getUser(c *gin.Context) {
	applyDelay(c)
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid user ID"})
		return
	}

	for _, user := range users {
		if user.ID == id {
			c.JSON(http.StatusOK, user)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"message": "User not found"})
}

func searchUsers(c *gin.Context) {
	applyDelay(c)
	query := strings.ToLower(c.Query("q"))
	limit, skip := getPaginationParams(c)

	var filtered []User
	for _, user := range users {
		if strings.Contains(strings.ToLower(user.FirstName), query) ||
			strings.Contains(strings.ToLower(user.LastName), query) ||
			strings.Contains(strings.ToLower(user.Username), query) ||
			strings.Contains(strings.ToLower(user.Email), query) {
			filtered = append(filtered, user)
		}
	}

	// Apply pagination
	end := skip + limit
	if end > len(filtered) {
		end = len(filtered)
	}
	if skip > len(filtered) {
		skip = len(filtered)
	}

	result := filtered[skip:end]

	c.JSON(http.StatusOK, gin.H{
		"users": result,
		"total": len(filtered),
		"skip":  skip,
		"limit": limit,
	})
}

// Posts endpoints
func getPosts(c *gin.Context) {
	applyDelay(c)
	limit, skip := getPaginationParams(c)

	// Apply pagination
	end := skip + limit
	if end > len(posts) {
		end = len(posts)
	}
	if skip > len(posts) {
		skip = len(posts)
	}

	result := posts[skip:end]

	c.JSON(http.StatusOK, gin.H{
		"posts": result,
		"total": len(posts),
		"skip":  skip,
		"limit": limit,
	})
}

func getPost(c *gin.Context) {
	applyDelay(c)
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid post ID"})
		return
	}

	for _, post := range posts {
		if post.ID == id {
			c.JSON(http.StatusOK, post)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"message": "Post not found"})
}

func searchPosts(c *gin.Context) {
	applyDelay(c)
	query := strings.ToLower(c.Query("q"))
	limit, skip := getPaginationParams(c)

	var filtered []Post
	for _, post := range posts {
		if strings.Contains(strings.ToLower(post.Title), query) ||
			strings.Contains(strings.ToLower(post.Body), query) {
			filtered = append(filtered, post)
		}
	}

	// Apply pagination
	end := skip + limit
	if end > len(filtered) {
		end = len(filtered)
	}
	if skip > len(filtered) {
		skip = len(filtered)
	}

	result := filtered[skip:end]

	c.JSON(http.StatusOK, gin.H{
		"posts": result,
		"total": len(filtered),
		"skip":  skip,
		"limit": limit,
	})
}

func getPostsByUser(c *gin.Context) {
	applyDelay(c)
	userIDStr := c.Param("userId")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid user ID"})
		return
	}

	limit, skip := getPaginationParams(c)

	var filtered []Post
	for _, post := range posts {
		if post.UserID == userID {
			filtered = append(filtered, post)
		}
	}

	// Apply pagination
	end := skip + limit
	if end > len(filtered) {
		end = len(filtered)
	}
	if skip > len(filtered) {
		skip = len(filtered)
	}

	result := filtered[skip:end]

	c.JSON(http.StatusOK, gin.H{
		"posts": result,
		"total": len(filtered),
		"skip":  skip,
		"limit": limit,
	})
}

// Todos endpoints
func getTodos(c *gin.Context) {
	applyDelay(c)
	limit, skip := getPaginationParams(c)

	// Apply pagination
	end := skip + limit
	if end > len(todos) {
		end = len(todos)
	}
	if skip > len(todos) {
		skip = len(todos)
	}

	result := todos[skip:end]

	c.JSON(http.StatusOK, gin.H{
		"todos": result,
		"total": len(todos),
		"skip":  skip,
		"limit": limit,
	})
}

func getTodo(c *gin.Context) {
	applyDelay(c)
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid todo ID"})
		return
	}

	for _, todo := range todos {
		if todo.ID == id {
			c.JSON(http.StatusOK, todo)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"message": "Todo not found"})
}

func getRandomTodo(c *gin.Context) {
	applyDelay(c)
	if len(todos) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "No todos available"})
		return
	}

	randomIndex := rand.Intn(len(todos))
	c.JSON(http.StatusOK, todos[randomIndex])
}

func getTodosByUser(c *gin.Context) {
	applyDelay(c)
	userIDStr := c.Param("userId")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid user ID"})
		return
	}

	limit, skip := getPaginationParams(c)

	var filtered []Todo
	for _, todo := range todos {
		if todo.UserID == userID {
			filtered = append(filtered, todo)
		}
	}

	// Apply pagination
	end := skip + limit
	if end > len(filtered) {
		end = len(filtered)
	}
	if skip > len(filtered) {
		skip = len(filtered)
	}

	result := filtered[skip:end]

	c.JSON(http.StatusOK, gin.H{
		"todos": result,
		"total": len(filtered),
		"skip":  skip,
		"limit": limit,
	})
}
