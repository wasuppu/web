package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func main() {
	// dataSourceName := fmt.Sprintf("root:root@tcp(localhost:3306)/goblog?charset=utf8&loc=%s&parseTime=true&defaultAuth=mysql_native_password", url.QueryEscape("Asia/Shanghai"))
	dataSourceName := fmt.Sprintf("admin:admin@tcp(localhost:3306)/goblog?charset=utf8&loc=%s&parseTime=true", url.QueryEscape("Asia/Shanghai"))

	// dataSourceName := fmt.Sprintf("admin:admin@tcp(localhost:3306)/?charset=utf8&loc=%s&parseTime=true", url.QueryEscape("Asia/Shanghai"))

	db, err := sql.Open("mysql", dataSourceName)
	if err != nil {
		log.Fatal("连接数据库异常:", err)
	}
	defer db.Close()

	createDB(db)

	// createBlogCategory(db)

	// categories := []Category{{1, "Go"}, {2, "Java"}}
	// for _, category := range categories {
	// 	insertBlogCategory(db, category)
	// }

	createBlogPost(db)
	insertPostData(db)

	// createBlogUser(db)
	// insertBlogUser(db)

	db.SetMaxIdleConns(5)
	db.SetMaxOpenConns(100)
	db.SetConnMaxLifetime(time.Minute * 3)
	db.SetConnMaxIdleTime(time.Minute * 1)

	if err = db.Ping(); err != nil {
		log.Fatal("数据库无法连接:", err)
	}

	DB = db
}

func createDB(db *sql.DB) {
	_, err := db.Exec("CREATE DATABASE IF NOT EXISTS goblog CHARACTER SET utf8 COLLATE utf8_general_ci;")
	if err != nil {
		log.Fatal("创建数据库失败:", err)
	}
}

func createBlogCategory(db *sql.DB) {
	statement := `
    CREATE TABLE IF NOT EXISTS blog_category (
		cid INT AUTO_INCREMENT PRIMARY KEY,
		name VARCHAR(50) NOT NULL,
		create_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		update_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
	) ENGINE=InnoDB DEFAULT CHARSET=utf8 COLLATE=utf8_general_ci`

	if _, err := db.Exec(statement); err != nil {
		log.Fatal("创建表 blog_category 失败:", err)
	}
}

type Category struct {
	Cid  int
	Name string
}

func insertBlogCategory(db *sql.DB, item Category) {
	statement := "INSERT INTO blog_category (cid, name) VALUES (?, ?)"
	if _, err := db.Exec(statement, item.Cid, item.Name); err != nil {
		log.Printf("插入数据失败(cid:%d): %v", item.Cid, err)
	}
}

func createBlogPost(db *sql.DB) {
	statement := `
	CREATE TABLE IF NOT EXISTS blog_post (
		pid INT AUTO_INCREMENT PRIMARY KEY,
		title VARCHAR(255) NOT NULL,
		content LONGTEXT,
		markdown LONGTEXT,
		category_id INT NOT NULL,
		user_id BIGINT NOT NULL,
		view_count INT DEFAULT 0,
		type TINYINT DEFAULT 1,
		slug VARCHAR(100),
		create_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		update_at DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		INDEX idx_category (category_id),
		INDEX idx_user (user_id),
		FULLTEXT INDEX ft_content (title, content)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8;`

	if _, err := db.Exec(statement); err != nil {
		log.Fatal("创建表 blog_post 失败:", err)
	}
}

type Post struct {
	Pid        int
	Title      string
	Slug       string
	Content    string
	Markdown   string
	CategoryId int
	UserId     int
	ViewCount  int
	Type       int
}

func insertPostData(db *sql.DB) error {
	posts := []Post{
		{
			Title: "Go语言并发编程实战", Content: "深入讲解goroutine和channel的使用技巧...",
			Markdown: "## Go并发模型\n`go`关键字启动协程...", CategoryId: 1, UserId: 1,
			ViewCount: 0, Type: 0, Slug: "go-concurrency",
		},
		{
			Title: "Java Spring Boot入门指南", Content: "从零开始构建RESTful API...",
			Markdown: "```java\n@RestController\npublic class...", CategoryId: 2, UserId: 1,
			ViewCount: 0, Type: 0, Slug: "spring-boot-guide",
		},
		{
			Title: "Go内存管理机制", Content: "详细解析堆栈内存分配与垃圾回收...",
			Markdown: "### 内存分配\n`new`和`make`的区别...", CategoryId: 1, UserId: 1,
			ViewCount: 0, Type: 0, Slug: "go-memory-management",
		},
		{
			Title: "Java集合框架深度解析", Content: "HashMap和ConcurrentHashMap实现原理...",
			Markdown: "## 哈希碰撞处理\n- 链表法\n- 红黑树...", CategoryId: 2, UserId: 1,
			ViewCount: 0, Type: 0, Slug: "java-collections",
		},
		{
			Title: "Go标准库设计哲学", Content: "net/http与encoding/json包的最佳实践...",
			Markdown: "```go\nhttp.HandleFunc(\"/\", func(w http.ResponseWriter, r *http.Request) {\n    fmt.Fprintf(w, \"Hello, %s!\", r.URL.Path[1:])\n})\n```", CategoryId: 1, UserId: 1,
			ViewCount: 0, Type: 0, Slug: "go-standard-library",
		},
		{
			Title: "Java虚拟机原理", Content: "类加载机制与JIT编译优化...",
			Markdown: "### 内存区域\n- 方法区\n- 堆\n- 栈...", CategoryId: 2, UserId: 1,
			ViewCount: 0, Type: 0, Slug: "jvm-principle",
		},
		{
			Title: "Go微服务开发实践", Content: "基于gRPC和etcd的服务治理方案...",
			Markdown: "## 服务发现\n```go\nclient, _ := pb.NewYourServiceClient(conn)\n```", CategoryId: 1, UserId: 1,
			ViewCount: 0, Type: 0, Slug: "go-microservices",
		},
		{
			Title: "Java并发编程进阶", Content: "AQS框架与线程池源码解析...",
			Markdown: "```java\nExecutorService executor = Executors.newFixedThreadPool(4);\n```", CategoryId: 2, UserId: 1,
			ViewCount: 0, Type: 0, Slug: "java-concurrency",
		},
		{
			Title: "Go性能优化技巧", Content: "pprof工具使用与benchmark测试...",
			Markdown: "### 内存分析\n`go tool pprof`命令详解...", CategoryId: 1, UserId: 1,
			ViewCount: 0, Type: 0, Slug: "go-performance",
		},
		{
			Title: "Java设计模式实战", Content: "Spring框架中的设计模式应用...",
			Markdown: "## 工厂模式\n`@Configuration`注解实现...", CategoryId: 2, UserId: 1,
			ViewCount: 0, Type: 0, Slug: "java-design-patterns",
		},
		{
			Title: "Go Web开发框架对比", Content: "Gin与Echo框架特性分析...",
			Markdown: "### 路由性能\nGin的快速路由实现...", CategoryId: 1, UserId: 1,
			ViewCount: 0, Type: 0, Slug: "go-web-frameworks",
		},
	}

	for _, post := range posts {
		query := `INSERT INTO blog_post
		(title, content, markdown, category_id, user_id, view_count, type, slug)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`

		_, err := db.Exec(query,
			post.Title, post.Content, post.Markdown,
			post.CategoryId, post.UserId, post.ViewCount,
			post.Type, post.Slug)
		if err != nil {
			return err
		}
	}
	return nil
}

func createBlogUser(db *sql.DB) {
	statement := `
    CREATE TABLE IF NOT EXISTS blog_user (
        uid INT AUTO_INCREMENT PRIMARY KEY,
        user_name VARCHAR(50) NOT NULL COMMENT '用户名',
        passwd VARCHAR(255) NOT NULL COMMENT '密码(建议存储加密后的值)',
        avatar VARCHAR(255) DEFAULT NULL COMMENT '头像URL',
        create_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
        update_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
                  ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
        INDEX idx_user_name (user_name)
    ) ENGINE=InnoDB COMMENT='博客用户信息表';`

	if _, err := db.Exec(statement); err != nil {
		log.Fatal("创建表 blog_user 失败:", err)
	}
}

func insertBlogUser(db *sql.DB) error {
	statement := `INSERT INTO blog_user
(user_name, passwd, avatar, create_at, update_at)
VALUES
('dev_user', 'userpassword.',
 '',
 DEFAULT, DEFAULT);`
	if _, err := db.Exec(statement); err != nil {
		log.Printf("%s", err.Error())
		return err
	}
	return nil
}
