package downloadtools

import (
	"io"

	"github.com/gongt/go/internal/errors"
)

var _ Target = (*StreamTarget)(nil)

type creation_fn func(reset bool) (io.WriteCloser, error)

type StreamTarget struct {
	metadata *DownloadMetadata
	stream   io.WriteCloser
	creation creation_fn
}

func Stream(createWriter creation_fn, metadata *DownloadMetadata) *StreamTarget {
	if metadata == nil {
		metadata = &DownloadMetadata{TotalBytes: -1}
	}
	return &StreamTarget{metadata: metadata, creation: createWriter}
}

func (s *StreamTarget) Reset() error {
	if s.creation == nil {
		return errors.NewAnonymous("下载流工厂不能为空")
	}
	if s.stream != nil {
		if err := s.stream.Close(); err != nil {
			return errors.Extend(err, "关闭下载流失败")
		}
		s.stream = nil
	}
	*s.metadata = DownloadMetadata{TotalBytes: -1}
	w, err := s.creation(true)
	if err != nil {
		return errors.Extend(err, "重置下载流失败")
	}
	if w == nil {
		return errors.NewAnonymous("重置下载流时返回了空写入器")
	}
	s.stream = w
	return nil
}

func (s *StreamTarget) Initialize() error {
	if s.creation == nil {
		return errors.NewAnonymous("下载流工厂不能为空")
	}
	w, err := s.creation(false)
	if err != nil {
		return errors.Extend(err, "创建下载流失败")
	}
	if w == nil {
		return errors.NewAnonymous("创建下载流时返回了空写入器")
	}
	s.stream = w
	return nil
}

func (s *StreamTarget) Done(_ error) error {
	if s.stream == nil {
		return nil
	}
	err := s.stream.Close()
	s.stream = nil
	if err != nil {
		return errors.Extend(err, "关闭下载流失败")
	}
	return nil
}

func (s *StreamTarget) GetMetadata() *DownloadMetadata {
	return s.metadata
}

func (s *StreamTarget) GetWriter() io.Writer {
	return s.stream
}
