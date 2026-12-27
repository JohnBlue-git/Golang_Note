#ifndef GOLANG_NOTES_CH06_FFI_NATIVE_H
#define GOLANG_NOTES_CH06_FFI_NATIVE_H

#include <stddef.h>
#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

typedef struct {
	int32_t x;
	int32_t y;
} c_point;

int64_t c_add_i64(int64_t left, int64_t right);
int64_t c_manhattan(c_point point);
size_t c_string_byte_length(const char *value);

int64_t cpp_add_i64(int64_t left, int64_t right);
int64_t cpp_manhattan(c_point point);
size_t cpp_string_byte_length(const char *value);

#ifdef __cplusplus
}
#endif

#endif
