package idgen

import (
	"errors"
	"fmt"
	"math/bits"

	yidgen "github.com/yitter/idgenerator-go/idgen"
)

type Config struct {
	WorkerId          uint16 `yaml:"worker_id" json:"worker_id"`
	WorkerIdBitLength byte   `yaml:"worker_id_bit_length" json:"worker_id_bit_length"` // 默认 4（最多 16 节点）
	SeqBitLength      byte   `yaml:"seq_bit_length" json:"seq_bit_length"`             // 默认 6
	BaseTime          int64  `yaml:"base_time" json:"base_time"`                       // 可选，毫秒时间戳
}

type Generator struct {
	gen *yidgen.DefaultIdGenerator
}

// New 创建一个独立的雪花 ID 生成器实例。
// 默认 WorkerIdBitLength=4（支持 0~15），当传入更大的 workId 时自动按需扩位，避免底层 panic。
func New(workId uint16) *Generator {
	bitLen := byte(4)
	if workId > 15 {
		bitLen = byte(bits.Len16(workId))
		if bitLen > 16 {
			bitLen = 16
		}
	}
	seqLen := byte(6)
	if int(bitLen)+int(seqLen) > 22 {
		seqLen = byte(22 - int(bitLen))
		if seqLen < 3 {
			seqLen = 3
		}
	}
	options := yidgen.NewIdGeneratorOptions(workId)
	options.WorkerIdBitLength = bitLen
	options.SeqBitLength = seqLen
	return &Generator{
		gen: yidgen.NewDefaultIdGenerator(options),
	}
}

// NewWithConfig 根据显式配置创建雪花 ID 生成器并校验参数边界。
func NewWithConfig(c *Config) (*Generator, error) {
	if c == nil {
		return nil, errors.New("idgen 配置不能为空")
	}
	workerBitLen := c.WorkerIdBitLength
	if workerBitLen == 0 {
		workerBitLen = 4
	}
	if workerBitLen < 1 || workerBitLen > 15 {
		return nil, fmt.Errorf("WorkerIdBitLength 超出有效范围 [1, 15]: %d", workerBitLen)
	}
	seqBitLen := c.SeqBitLength
	if seqBitLen == 0 {
		seqBitLen = 6
	}
	if seqBitLen < 3 || seqBitLen > 21 {
		return nil, fmt.Errorf("SeqBitLength 超出有效范围 [3, 21]: %d", seqBitLen)
	}
	if int(workerBitLen)+int(seqBitLen) > 22 {
		return nil, fmt.Errorf("WorkerIdBitLength(%d) + SeqBitLength(%d) 不能超过 22", workerBitLen, seqBitLen)
	}
	maxWorkerID := uint16((1 << workerBitLen) - 1)
	if c.WorkerId > maxWorkerID {
		return nil, fmt.Errorf("WorkerId(%d) 超过最大值 %d (WorkerIdBitLength=%d)", c.WorkerId, maxWorkerID, workerBitLen)
	}

	options := yidgen.NewIdGeneratorOptions(c.WorkerId)
	options.WorkerIdBitLength = workerBitLen
	options.SeqBitLength = seqBitLen
	if c.BaseTime > 0 {
		options.BaseTime = c.BaseTime
	}
	return &Generator{
		gen: yidgen.NewDefaultIdGenerator(options),
	}, nil
}

func (g *Generator) NextId() int64 {
	return g.gen.NewLong()
}
