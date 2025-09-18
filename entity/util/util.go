package util

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"path"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const (
	TsFormat         = "2006-01-02 15:04:05"
	TsFileNameFormat = "2006_01_02_150405"
)

func GetUrlInt32(key string, r *http.Request) (int32, error) {
	value := r.URL.Query().Get(key)
	s, err := strconv.ParseInt(value, 10, 32)
	if err != nil {
		log.Errorf("%T, %v\n", s, s)
		return 0, errs.New(13000, "get int32 failed")
	}
	return int32(s), nil
}

func GetUrlString(key string, r *http.Request) (string, error) {
	return r.URL.Query().Get(key), nil
}

func GetUrlJsonFileToMap(url string) (map[string]interface{}, error) {
	var res map[string]interface{}
	rsp, err := http.Get(url)
	if err != nil {
		log.Errorf("exec get:%v false error:%v", url, err.Error())
		return res, err
	}
	err = json.NewDecoder(rsp.Body).Decode(&res)
	return res, err
}

func GetUrlText(url string) ([]byte, error) {
	rsp, err := http.Get(url)
	if err != nil {
		log.Errorf("exec get:%v false error:%v", url, err.Error())
		return nil, err
	}
	defer rsp.Body.Close()
	body, err := ioutil.ReadAll(rsp.Body)
	return body, err
}

func ReadFileStr(filePath string) (string, error) {
	f, err := ioutil.ReadFile(filePath)
	if err != nil {
		log.Errorf("read fail %f, filePath %f", err, filePath)
	}
	return string(f), err
}

func ReadFileByte(filePath string) ([]byte, error) {
	f, err := ioutil.ReadFile(filePath)
	if err != nil {
		log.Errorf("read fail %f, filePath %f", err, filePath)
	}
	return f, err
}

func GetRandSession() string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	num := r.Intn(999999)
	return strconv.Itoa(num)
}

func Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func WriteDataFile(data []byte, chatId string, round int32) {

	// 检查目录是否存在
	currentTime := time.Now()
	formattedTime := currentTime.Format(TsFileNameFormat)
	dirPath := "./dump"
	filePath := fmt.Sprintf("%v/%v-%v_%v", dirPath, formattedTime, chatId, round)
	_, err := os.Stat(dirPath)
	if os.IsNotExist(err) {
		// 目录不存在，创建目录
		err := os.MkdirAll(dirPath, os.ModePerm)
		if err != nil {
			log.Errorf("无法创建目录: %v", err)
		}
	}
	file, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Errorf("error: %v", err)
	}
	defer file.Close()
	// 写入数据
	_, err = file.Write(data)

	if err != nil {
		log.Errorf("error: %v", err)
	}
}

// 去除标点
func RemovePunctuation(input string) string {
	reg, err := regexp.Compile("[\\p{P}]+")
	if err != nil {
		fmt.Printf("Error compiling regex: %v", err)
		return input
	}
	return reg.ReplaceAllString(input, "")
}

// 计算汉字个数
func UnicodeHanCount(s string) int {
	count := 0
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			count++
		}
	}
	return count
}

// 将字符串中的大写字母转为小写字母
func ConvertStrToLower(str string) string {
	bytes := []byte(str)
	for i, char := range bytes {
		if char >= 'A' && char <= 'Z' {
			bytes[i] = char + 32
		}
	}
	return string(bytes)
}

func DeepCopyJson[T any](origin *T) *T {
	ret := new(T)
	data, err := json.Marshal(origin)
	if err != nil {
		return nil
	}
	err = json.Unmarshal(data, ret)
	if err != nil {
		return nil
	}
	return ret
}

func IsOnlyPunctuationSpaceNewline(s string) bool {
	// 正则表达式包含了中英文标点符号、空格和换行符
	reg := regexp.MustCompile(`^[\p{P}\p{Z}\n\r]*$`)
	return reg.MatchString(s)
}

// 判断一个rune是否是中英文标点符号
func IsPunctuation(r rune) bool {
	// 判断是否为英文标点
	if unicode.IsPunct(r) {
		return true
	}

	// 判断是否为中文标点
	if r >= '\u3000' && r <= '\u303F' {
		return true
	}

	return false
}

func CheckAndSplit(s string) (bool, []string) {
	// 正则表达式匹配 "嘻嘻" 后面跟一个中/英文标点符号
	re := regexp.MustCompile(`嘻嘻[，。！？~,.!?]`)
	matches := re.FindAllString(s, -1)

	// 如果没有匹配到 "嘻嘻" 后面跟一个中/英文标点符号，返回 false 和空切片
	if len(matches) == 0 {
		return false, []string{}
	}

	// 使用正则表达式分割字符串
	split := re.Split(s, -1)

	// 创建一个新的切片来存储结果
	result := make([]string, 0, len(matches)+len(split))

	// 将分割的字符串和匹配的字符串交替添加到结果切片中
	for i := 0; i < len(split) || i < len(matches); i++ {
		if i < len(matches) {
			result = append(result, matches[i])
		}
		if i < len(split) {
			result = append(result, split[i])
		}
	}

	return true, result
}

func MutiCheckAndSplit(s string, reSlice []string) (bool, []string) {
	// 创建一个新的切片来存储所有的匹配项
	allMatches := make([]string, 0)

	// 遍历所有的正则表达式
	for _, reStr := range reSlice {
		// 编译正则表达式
		re := regexp.MustCompile(reStr)

		// 查找所有的匹配项
		matches := re.FindAllString(s, -1)

		// 将匹配项添加到 allMatches 切片中
		allMatches = append(allMatches, matches...)

		// 使用正则表达式分割字符串
		s = re.ReplaceAllString(s, " ")
	}

	// 如果没有匹配到任何项，返回 false 和空切片
	if len(allMatches) == 0 {
		return false, []string{}
	}

	// 使用空格分割字符串
	split := strings.Fields(s)

	// 创建一个新的切片来存储结果
	result := make([]string, 0, len(allMatches)+len(split))

	// 将分割的字符串和匹配的字符串交替添加到结果切片中
	for i := 0; i < len(split) || i < len(allMatches); i++ {
		if i < len(allMatches) {
			result = append(result, allMatches[i])
		}
		if i < len(split) {
			result = append(result, split[i])
		}
	}

	return true, result
}

// 返回ctx中的key对应的string类型的value，如果没有或类型不对则返回空字符串
func GetCtxStringValue(ctx context.Context, key string) string {
	v_i := ctx.Value(key)
	if v_i != nil {
		v_s, ok := v_i.(string)
		if ok {
			return v_s
		}
	}
	return ""
}


// StructCopy 拷贝结构体
func StructCopy[T, U any](source *T, target *U) *U {
	if source == nil {
		return nil
	}
	data, err := json.Marshal(source)
	if err != nil {
		return nil
	}
	err = json.Unmarshal(data, target)
	if err != nil {
		log.Infof("StructCopy json.Unmarshal err:%v", err)
		return nil
	}
	return target
}

func CommonRecorver(ctx context.Context) {
	if err := recover(); err != nil {
		buf := make([]byte, 4096)
		n := runtime.Stack(buf, false)
		FieldLog(ctx, Stage, "panic").Errorf("Panic: %v\n%s\n", err, buf[:n])
	}
}

func JsonTrans(input any, output any) {
	data, _ := json.Marshal(input)
	json.Unmarshal(data, output)
}

func GetRandId() string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	num := r.Intn(999999999)
	return strconv.Itoa(num)
}

// isBlank 判断是否为完全为不可见字符
func IsBlank(s string) bool {
	// checks if a string is blank (empty or only contains whitespace)
	return len(strings.TrimSpace(s)) == 0
}

// url
func UrlExtension(rawURL string) (string, error) {
	// 解析 URL
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		retErr := fmt.Errorf("")
		return "", retErr
	}

	// 获取路径部分
	filePath := parsedURL.Path

	// 提取文件扩展名
	ext := path.Ext(filePath)

	// 去掉前导的点号
	if len(ext) > 0 {
		ext = strings.TrimPrefix(ext, ".")
	}

	return ext, nil
}
