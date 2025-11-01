package context

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
)

var Context = NewContext()

type MsContext struct {
	Request  *http.Request
	W        http.ResponseWriter
	routers  map[string]func(ctx *MsContext)
	pathArgs map[string]map[string]string
}

func NewContext() *MsContext {
	ctx := &MsContext{}
	ctx.routers = make(map[string]func(ctx2 *MsContext))
	ctx.pathArgs = make(map[string]map[string]string)
	return ctx
}

var UrlTree = NewTrie()

type Trie struct {
	next   map[string]*Trie
	isWord bool
}

func NewTrie() Trie {
	root := new(Trie)
	root.next = make(map[string]*Trie)
	root.isWord = false
	return *root
}

func (t *Trie) Insert(word string) {
	for _, v := range strings.Split(word, "/") {
		if t.next[v] == nil {
			node := new(Trie)
			node.next = make(map[string]*Trie)
			node.isWord = false
			t.next[v] = node
		}

		if v == "*" || strings.Contains(v, "{") {
			t.isWord = true
		}
		t = t.next[v]
	}

	t.isWord = true
}

func (t *Trie) Search(word string) (isHave bool, arg map[string]string) {
	arg = make(map[string]string)
	isHave = false
	for _, v := range strings.Split(word, "/") {
		if t.isWord {
			for k := range t.next {
				if strings.Contains(k, "{") {
					key := strings.Replace(k, "{", "", -1)
					key = strings.Replace(key, "}", "", -1)
					arg[key] = v
				}
				v = k
			}
		}
		if t.next[v] == nil {
			log.Println("找不到了, 匹配不上")
			return
		}
		t = t.next[v]
	}

	if len(t.next) == 0 {
		isHave = t.isWord
		return
	}

	return
}

func (ctx *MsContext) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx.W = w
	ctx.Request = r
	path := r.URL.Path
	f := ctx.routers[path]
	if f == nil {
		for key, value := range ctx.routers {
			reg, _ := regexp.Compile(`(/\\w+)*(/{\\w+})+(/\\w+)*`)
			match := reg.MatchString(key)
			if !match {
				continue
			}
			isHav, args := UrlTree.Search(path)
			if isHav {
				ctx.pathArgs[path] = args
				value(ctx)
			}
		}
	} else {
		f(ctx)
	}
}

func (ctx *MsContext) Handler(url string, f func(context *MsContext)) {
	UrlTree.Insert(url)
	ctx.routers[url] = f
}

func (ctx *MsContext) GetPathVariable(key string) string {
	return ctx.pathArgs[ctx.Request.URL.Path][key]
}

func (ctx *MsContext) GetForm(key string) (string, error) {
	if err := ctx.Request.ParseForm(); err != nil {
		log.Println("表单获取失败：", err)
		return "", err
	}
	return ctx.Request.Form.Get(key), nil
}

func (ctx *MsContext) GetJson(key string) interface{} {
	var params map[string]interface{}
	body, _ := io.ReadAll(ctx.Request.Body)
	_ = json.Unmarshal(body, &params)
	return params[key]
}
