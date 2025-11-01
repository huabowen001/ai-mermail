package internal

import (
	"bufio"
	"bytes"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"os/exec"
	"time"
)

// Generator provides the ability to generate a diagram.
type Generator interface {
	// Generate generates the given diagram.
	Generate(diagram *Diagram) error
	// CleanUp removes any diagrams that haven't used within the given duration.
	CleanUp(duration time.Duration) error
}

// NewGenerator returns a generator that can be used to generate diagrams.
func NewGenerator(cache DiagramCache, storage *DiagramStorage, mermaidCLIPath string, puppeteerConfigPath string) Generator {
	return &cachingGenerator{
		cache:               cache,
		storage:             storage,
		mermaidCLIPath:      mermaidCLIPath,
		puppeteerConfigPath: puppeteerConfigPath,
	}
}

// cachingGenerator is an implementation of Generator.
type cachingGenerator struct {
	cache               DiagramCache
	storage             *DiagramStorage
	mermaidCLIPath      string
	puppeteerConfigPath string
}

// Generate generates the given diagram.
func (c cachingGenerator) Generate(diagram *Diagram) error {
	has, err := c.cache.Has(diagram)
	if err != nil {
		return fmt.Errorf("cache.Has failed: %w", err)
	}
	if has {
		cached, err := c.cache.Get(diagram)
		if err != nil {
			return fmt.Errorf("cache.Get failed: %w", err)
		}
		*diagram = *cached

		// Update diagram last touched date
		diagram.Touch()
		if err := c.cache.Store(diagram); err != nil {
			return fmt.Errorf("cache.Store failed: %w", err)
		}

		return nil
	}

	diagram.Touch()
	if err := c.generate(diagram); err != nil {
		return fmt.Errorf("cachingGenerater.generate failed: %w", err)
	}
	if err := c.cache.Store(diagram); err != nil {
		return fmt.Errorf("cache.Store failed: %w", err)
	}
	return nil
}

// generate does the actual file generation and stores to database.
func (c cachingGenerator) generate(diagram *Diagram) error {
	id, err := diagram.ID()
	if err != nil {
		return fmt.Errorf("cannot get diagram ID: %w", err)
	}

	// 创建临时文件用于生成
	tempInFile, err := ioutil.TempFile("", id+"_*.mmd")
	if err != nil {
		return fmt.Errorf("could not create temp input file: %w", err)
	}
	tempInPath := tempInFile.Name()
	defer os.Remove(tempInPath)

	if _, err := tempInFile.Write(diagram.description); err != nil {
		tempInFile.Close()
		return fmt.Errorf("could not write to temp input file: %w", err)
	}
	tempInFile.Close()

	// 创建临时输出文件
	tempOutFile, err := ioutil.TempFile("", id+"_*."+diagram.imgType)
	if err != nil {
		return fmt.Errorf("could not create temp output file: %w", err)
	}
	tempOutPath := tempOutFile.Name()
	tempOutFile.Close()
	defer os.Remove(tempOutPath)

	// 检查 mermaid-cli 是否存在
	_, err = os.Stat(c.mermaidCLIPath)
	if os.IsNotExist(err) {
		return fmt.Errorf("mermaid executable does not exist: %w", err)
	}
	if err != nil {
		return fmt.Errorf("could not stat mermaid executable: %w", err)
	}

	// 执行 mermaid-cli
	args := []string{
		"-i", tempInPath,
		"-o", tempOutPath,
	}
	if c.puppeteerConfigPath != "" {
		args = append(args, "-p", c.puppeteerConfigPath)
	}

	cmd := exec.Command(c.mermaidCLIPath, args...)
	var stdOut bytes.Buffer
	var stdErr bytes.Buffer
	cmd.Stdout = bufio.NewWriter(&stdOut)
	cmd.Stderr = bufio.NewWriter(&stdErr)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed when executing mermaid: %w: %s: %s", err, stdOut.String(), stdErr.String())
	}
	log.Printf("Generated: %s: %s: %s", id, stdOut.String(), stdErr.String())

	// 读取生成的图片数据
	imageData, err := ioutil.ReadFile(tempOutPath)
	if err != nil {
		return fmt.Errorf("could not read generated image: %w", err)
	}

	// 存储到数据库
	if err := c.storage.Store(id, string(diagram.description), imageData, diagram.imgType); err != nil {
		return fmt.Errorf("could not store diagram to database: %w", err)
	}

	// 设置 Output 为数据库标识
	diagram.Output = fmt.Sprintf("db://%s", id)

	return nil
}

// CleanUp removes any diagrams that haven't used within the given duration.
func (c cachingGenerator) CleanUp(duration time.Duration) error {
	log.Printf("Running cleanup")
	diagrams, err := c.cache.GetAll()
	if err != nil {
		return fmt.Errorf("could not get cached diagrams: %w", err)
	}
	for _, d := range diagrams {
		if !d.TouchedInDuration(duration) {
			if err := c.delete(d); err != nil {
				return fmt.Errorf("could not delete diagram: %w", err)
			}
		}
	}
	return nil
}

// delete removes diagram from database and cache.
func (c cachingGenerator) delete(diagram *Diagram) error {
	id, err := diagram.ID()
	if err != nil {
		return fmt.Errorf("cannot get diagram ID: %w", err)
	}

	log.Printf("Cleaning up diagram: %s", id)

	// 从数据库删除
	if err := c.storage.Delete(id); err != nil {
		return fmt.Errorf("could not delete diagram from database: %w", err)
	}

	// 从缓存删除
	if err := c.cache.Delete(diagram); err != nil {
		return fmt.Errorf("could not remove diagram from cache: %w", err)
	}

	return nil
}
