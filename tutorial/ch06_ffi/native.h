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

// Addition functions return 1 on success and 0 on overflow or a null result.
int c_add_i64(int64_t left, int64_t right, int64_t *result);
int64_t c_manhattan(c_point point);
size_t c_string_byte_length(const char *value);

int cpp_add_i64(int64_t left, int64_t right, int64_t *result);
int64_t cpp_manhattan(c_point point);
size_t cpp_string_byte_length(const char *value);

#ifdef __cplusplus
}
#endif

#endif
