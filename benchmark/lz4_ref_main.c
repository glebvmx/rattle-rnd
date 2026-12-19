/* A speed baseline: upstream liblz4, the C library that the kernel port follows. */
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include "lz4_reference.h"

static double now_seconds(void) {
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return (double)ts.tv_sec + (double)ts.tv_nsec * 1e-9;
}

int main(int argc, char **argv) {
    if (argc < 3) {
        fprintf(stderr, "usage: %s <input> <compressed> [rounds]\n", argv[0]);
        return 2;
    }
    int rounds = argc > 3 ? atoi(argv[3]) : 5;
    FILE *f = fopen(argv[1], "rb");
    if (!f) { perror(argv[1]); return 1; }
    fseek(f, 0, SEEK_END);
    long in_size = ftell(f);
    fseek(f, 0, SEEK_SET);
    char *input = malloc((size_t)in_size);
    if (fread(input, 1, (size_t)in_size, f) != (size_t)in_size) { perror("read"); return 1; }
    fclose(f);
    size_t cap = (size_t)LZ4_compressBound(in_size);
    char *compressed = malloc(cap);
    int csize = LZ4_compress_default(input, compressed, (int)in_size, (int)cap);
    if (csize <= 0) { fprintf(stderr, "compress failed\n"); return 1; }
    FILE *cf = fopen(argv[2], "wb");
    if (cf) { fwrite(compressed, 1, (size_t)csize, cf); fclose(cf); }
    char *out = malloc((size_t)in_size);
    LZ4_decompress_safe(compressed, out, csize, (int)in_size);
    double best = 1e30;
    for (int r = 0; r < rounds; r++) {
        double t0 = now_seconds();
        int dsize = LZ4_decompress_safe(compressed, out, csize, (int)in_size);
        double t1 = now_seconds();
        if (dsize != in_size) { fprintf(stderr, "decompress mismatch\n"); return 1; }
        double dt = t1 - t0;
        if (dt < best) best = dt;
    }
    printf("liblz4 %.2f MB/s (best of %d rounds, %ld -> %d bytes)\n",
           (double)in_size / best / 1e6, rounds, in_size, csize);
    free(input); free(compressed); free(out);
    return 0;
}
