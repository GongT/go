package writers

import (
	"maps"
	"strconv"

	"github.com/gongt/go/x/errors/internal/readers"
)

type DetailsWriter interface {
	readers.Detailer

	// WithDetails 添加动态数据，兼容一般接口
	//   x.WithDetails("key1", "value1", "key2", "value2")
	WithDetails(detail_pairs ...any) ErrorEditable
	// SetDetails 添加动态数据
	SetDetails(details map[string]any) ErrorEditable
	// SetDetail 设置单个动态数据
	SetDetail(key string, value any) ErrorEditable
	// DelDetail 删除单个动态数据
	DeleteDetail(key string) ErrorEditable
}

var _ DetailsWriter = (*ErrorImpl)(nil)

// Details implements [readers.Detailer].
func (d *ErrorImpl) Details() map[string]any {
	if d.DetailRecords == nil {
		// 由于返回值允许修改，需要确保初始化
		d.DetailRecords = make(map[string]any)
	}
	return d.DetailRecords
}

// SetDetail implements [DetailsWriter].
func (d *ErrorImpl) SetDetail(key string, value any) ErrorEditable {
	d.Details()[key] = value
	return d
}

// SetDetails implements [DetailsWriter].
func (d *ErrorImpl) SetDetails(details map[string]any) ErrorEditable {
	maps.Copy(d.Details(), details)
	return d
}

// WithDetails implements [DetailsWriter].
func (d *ErrorImpl) WithDetails(detail_pairs ...any) ErrorEditable {
	if len(detail_pairs)%2 != 0 {
		panic("WithDetails: 参数数量必须为偶数")
	}
	m := d.Details()
	for i := 0; i < len(detail_pairs); i += 2 {
		key, ok := detail_pairs[i].(string)
		if !ok {
			panic("WithDetails: 第" + strconv.Itoa(i) + "个参数必须是字符串")
		}
		m[key] = detail_pairs[i+1]
	}
	return d
}

// DeleteDetail implements [DetailsWriter].
func (d *ErrorImpl) DeleteDetail(key string) ErrorEditable {
	delete(d.Details(), key)
	return d
}

// SetCode implements [LimitedUsageError].
func (d *ErrorImpl) SetCode(code int) int {
	if d.CodeStore.ok && d.CodeStore.Code == code {
		return code
	}

	old := d.CodeStore.Code

	d.Details()["code"] = code
	d.CodeStore.Code = code
	d.CodeStore.ok = true

	return old
}

// GetCode implements [readers.CodeStore].
func (d *ErrorImpl) GetCode() (int, bool) {
	if !d.CodeStore.ok {
		return -1, false
	}
	return d.CodeStore.Code, true
}
