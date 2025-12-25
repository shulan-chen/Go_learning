package redis

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/go-redis/redis/v8"
)

var ctx = context.Background()

func Start() {

	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "123456",
		DB:       0,
	})

	if pong, err := rdb.Ping(ctx).Result(); err != nil {
		log.Fatal("fail to connect redis")
		return
	} else {
		fmt.Println("connect sucessfully to redis:", pong)
	}

	// 👇 在这里调用各个示例函数
	demoString(rdb)
	demoHash(rdb)
	demoList(rdb)
	demoSet(rdb)
	demoSortedSet(rdb)

}

func demoString(rdb *redis.Client) {
	fmt.Println("\n=== 🧵 String 示例 ===")

	// 设置字符串
	err := rdb.Set(ctx, "user:name", "Alice", 0).Err()
	if err != nil {
		log.Fatal(err)
	}

	// 获取字符串
	name, err := rdb.Get(ctx, "user:name").Result()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("用户名:", name) // Alice

	// 计数器：原子自增
	rdb.Set(ctx, "page:views", 0, 0)
	rdb.Incr(ctx, "page:views")
	rdb.Incr(ctx, "page:views")
	views, _ := rdb.Get(ctx, "page:views").Int64()
	fmt.Println("页面访问量:", views) // 2

	// 设置带过期时间的 key（10秒后自动删除）
	rdb.Set(ctx, "temp:token", "abc123", 10*time.Second)
}
func demoHash(rdb *redis.Client) {
	fmt.Println("\n=== 🗃️ Hash 示例 ===")

	userKey := "user:1001"

	// 设置多个字段
	err := rdb.HSet(ctx, userKey, map[string]interface{}{
		"name":  "Bob",
		"email": "bob@example.com",
		"age":   30,
	}).Err()
	if err != nil {
		log.Fatal(err)
	}

	// 获取单个字段
	email, _ := rdb.HGet(ctx, userKey, "email").Result()
	fmt.Println("邮箱:", email)

	// 获取所有字段和值
	all, _ := rdb.HGetAll(ctx, userKey).Result()
	fmt.Println("用户信息:", all)

	// 检查字段是否存在
	exists, _ := rdb.HExists(ctx, userKey, "age").Result()
	fmt.Println("age 字段存在?", exists) // true

	// 删除某个字段
	rdb.HDel(ctx, userKey, "age")
}

func demoList(rdb *redis.Client) {
	fmt.Println("\n=== 📋 List 示例 ===")

	key := "news:feed"

	// 从左边推入（最新消息放最前面）
	rdb.LPush(ctx, key, "新闻3")
	rdb.LPush(ctx, key, "新闻2")
	rdb.LPush(ctx, key, "新闻1")

	// 从右边弹出（FIFO 队列）
	item, _ := rdb.RPop(ctx, key).Result()
	fmt.Println("弹出:", item) // 新闻3

	// 获取前2条（保留最新2条）
	top2, _ := rdb.LRange(ctx, key, 0, 1).Result()
	fmt.Println("最新2条:", top2) // [新闻2 新闻1]

	// 限制列表长度（只保留最近100条）
	rdb.LTrim(ctx, key, 0, 99)
}
func demoSet(rdb *redis.Client) {
	fmt.Println("\n=== 🔺 Set 示例 ===")

	tagsKey := "article:123:tags"

	// 添加标签
	rdb.SAdd(ctx, tagsKey, "go", "redis", "docker", "go") // "go" 只存一次

	// 获取所有标签
	tags, _ := rdb.SMembers(ctx, tagsKey).Result()
	fmt.Println("文章标签:", tags)

	// 随机抽一个标签
	randomTag, _ := rdb.SRandMember(ctx, tagsKey).Result()
	fmt.Println("随机标签:", randomTag)

	// 判断是否包含
	hasGo, _ := rdb.SIsMember(ctx, tagsKey, "go").Result()
	fmt.Println("包含 'go'?", hasGo)

	// 集合运算：比如找出同时喜欢 A 和 B 的用户
	rdb.SAdd(ctx, "user:likes:A", "u1", "u2", "u3")
	rdb.SAdd(ctx, "user:likes:B", "u2", "u3", "u4")
	common, _ := rdb.SInter(ctx, "user:likes:A", "user:likes:B").Result()
	fmt.Println("同时喜欢 A 和 B 的用户:", common) // [u2 u3]
}
func demoSortedSet(rdb *redis.Client) {
	fmt.Println("\n=== 📊 Sorted Set (ZSet) 示例 ===")

	leaderboard := "game:scores"

	// 添加玩家分数（分数可以是浮点数）
	rdb.ZAdd(ctx, leaderboard, &redis.Z{Score: 1500, Member: "Alice"})
	rdb.ZAdd(ctx, leaderboard, &redis.Z{Score: 2300, Member: "Bob"})
	rdb.ZAdd(ctx, leaderboard, &redis.Z{Score: 1800, Member: "Charlie"})

	// 获取排名前2（按分数从高到低）
	top2, _ := rdb.ZRevRangeWithScores(ctx, leaderboard, 0, 1).Result()
	fmt.Println("Top 2 玩家:")
	for _, z := range top2 {
		fmt.Printf("  %s: %.0f\n", z.Member, z.Score)
	}

	// 查询某人的排名（从0开始）
	rank, _ := rdb.ZRevRank(ctx, leaderboard, "Charlie").Result()
	fmt.Println("Charlie 的排名:", rank+1) // 第2名

	// 增加分数（原子操作）
	rdb.ZIncrBy(ctx, leaderboard, 100, "Alice")
	newScore, _ := rdb.ZScore(ctx, leaderboard, "Alice").Result()
	fmt.Println("Alice 新分数:", newScore) // 1600
}
