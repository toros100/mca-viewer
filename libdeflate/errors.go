package libdeflate

import "errors"

var ErrClosed = errors.New("already closed")
var ErrAlloc = errors.New("failed to allocate (in C)")
var ErrNoData = errors.New("no data")

var ErrNoOutputBuffer = errors.New("no output buffer provided (nil or length 0")

var ErrBadData = errors.New("libdeflate: failed to decompress: bad data")
var ErrInsufficientSpace = errors.New("libdeflate: failed to (de)compress: insufficient space")
var ErrShortOutput = errors.New("libdeflate: failed to decompress: output size less than expected")

var ErrCompressFailed = errors.New("libdeflate: failed to compress: insufficient space)")

var ErrInvalidLevel = errors.New("invalid compression level (use 0 to 12)")

var ErrInvalidFormat = errors.New("invalid format")
