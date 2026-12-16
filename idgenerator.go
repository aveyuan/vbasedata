package vbasedata

import (
	"errors"
	"fmt"
	"math/bits"

	"github.com/yitter/idgenerator-go/idgen"
)

type IdgeneratorConfig struct {
	WorkerId          uint16 `yaml:"worker_id" json:"worker_id"`
	WorkerIdBitLength byte   `yaml:"worker_id_bit_length" json:"worker_id_bit_length"` // 默认 4（最多 16 节点）
	SeqBitLength      byte   `yaml:"seq_bit_length" json:"seq_bit_length"`             // 默认 6
	BaseTime          int64  `yaml:"base_time" json:"base_time"`                       // 可选，毫秒时间戳
}

type Idgenerator struct {
	gen *idgen.DefaultIdGenerator
}

// NewIdgenerator 创建一个独立的雪花ID生成器实例。
// 使用 NewDefaultIdGenerator 而非全局的 idgen.SetIdGenerator，
// 这样多个实例（不同 workId）之间互不影响。
// 默认 WorkerIdBitLength=4（支持 0~15），当传入更大的 workId 时自动按需扩位，避免底层 panic。
func NewIdgenerator(workId uint16) *Idgenerator {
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
	options := idgen.NewIdGeneratorOptions(workId)
	options.WorkerIdBitLength = bitLen
	options.SeqBitLength = seqLen
	return &Idgenerator{
		gen: idgen.NewDefaultIdGenerator(options),
	}
}

// NewIdgeneratorWithConfig 根据显式配置创建雪花 ID 生成器并校验参数边界。
func NewIdgeneratorWithConfig(c *IdgeneratorConfig) (*Idgenerator, error) {
	if c == nil {
		return nil, errors.New("idgenerator 配置不能为空")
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

	options := idgen.NewIdGeneratorOptions(c.WorkerId)
	options.WorkerIdBitLength = workerBitLen
	options.SeqBitLength = seqBitLen
	if c.BaseTime > 0 {
		options.BaseTime = c.BaseTime
	}
	return &Idgenerator{
		gen: idgen.NewDefaultIdGenerator(options),
	}, nil
}

func (t *Idgenerator) NextId() int64 {
	return t.gen.NewLong()
}
