/* Reports whether LZ4_decompress_safe accepts a block, and what it decodes to. */
#include <stdio.h>
#include <stdlib.h>
#include "lz4_reference.h"
int main(int argc, char **argv) {
    if (argc < 2) return 2;
    FILE *f = fopen(argv[1], "rb");
    if (!f) return 2;
    fseek(f, 0, SEEK_END); long n = ftell(f); fseek(f, 0, SEEK_SET);
    char *src = malloc(n > 0 ? (size_t)n : 1);
    if (fread(src, 1, (size_t)n, f) != (size_t)n) return 2;
    fclose(f);
    int cap = 1 << 20;
    char *dst = malloc((size_t)cap);
    int r = LZ4_decompress_safe(src, dst, (int)n, cap);
    if (r < 0) { printf("REJECT\n"); return 0; }
    printf("ACCEPT %d ", r);
    for (int i = 0; i < r; i++) printf("%02x", (unsigned char)dst[i]);
    printf("\n");
    return 0;
}
