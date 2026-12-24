// The program wasi/cases.cjs runs. Build: zig cc -target wasm32-wasi -Os -s -o prog.wasm prog.c
#include <dirent.h>
#include <errno.h>
#include <fcntl.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>
#include <time.h>
#include <unistd.h>

static int byName(const void *a, const void *b) { return strcmp(*(char **)a, *(char **)b); }

static void try(const char *what, int r) { printf("%s: %s\n", what, r < 0 ? strerror(errno) : "ok"); }

int main(int argc, char **argv) {
	const char *how = argc > 1 ? argv[1] : "";
	if (!strcmp(how, "exit")) { fprintf(stderr, "leaving"); return atoi(argv[2]); }
	if (!strcmp(how, "crash")) { fprintf(stderr, "about to crash\n"); __builtin_trap(); }
	if (!strcmp(how, "upper")) {
		int c;
		while ((c = getchar()) != EOF) putchar(c >= 'a' && c <= 'z' ? c - 32 : c);
		return 0;
	}
	for (int i = 0; i < argc; i++) printf("arg %s\n", argv[i]);
	printf("env %s %s\n", getenv("A"), getenv("NONE") ? "set" : "unset");

	try("mkdir", mkdir("/work/dir", 0777));
	try("mkdir again", mkdir("/work/dir", 0777));
	FILE *f = fopen("/work/dir/a.txt", "w+");
	fprintf(f, "hello\nworld\n");
	fseek(f, 6, SEEK_SET);
	char line[64];
	printf("read %s", fgets(line, sizeof line, f));
	printf("at %ld\n", ftell(f));
	fclose(f);
	f = fopen("/work/dir/a.txt", "a");
	fprintf(f, "more\n");
	fclose(f);
	struct stat st;
	try("stat", stat("/work/dir/a.txt", &st));
	printf("size %lld file %d\n", (long long)st.st_size, S_ISREG(st.st_mode));
	try("rename", rename("/work/dir/a.txt", "/work/dir/b.txt"));
	try("stat old", stat("/work/dir/a.txt", &st));
	try("symlink", symlink("b.txt", "/work/dir/link"));
	try("truncate", truncate("/work/dir/link", 5));
	f = fopen("/work/dir/link", "r");
	printf("through link %s\n", fgets(line, sizeof line, f));
	fclose(f);
	for (int i = 0; i < 100; i++) { snprintf(line, sizeof line, "/work/dir/file number %03d", i); close(open(line, O_CREAT | O_WRONLY, 0666)); }

	char *names[200];
	int n = 0;
	DIR *d = opendir("/work/dir");
	for (struct dirent *e; (e = readdir(d));) if (e->d_name[0] != '.') names[n++] = strdup(e->d_name);
	closedir(d);
	qsort(names, n, sizeof *names, byName);
	printf("%d entries %s %s %s\n", n, names[0], names[1], names[n - 1]);
	for (int i = 0; i < n; i++) { snprintf(line, sizeof line, "/work/dir/%s", names[i]); if (unlink(line)) printf("unlink %s: %s\n", line, strerror(errno)); }
	try("rmdir", rmdir("/work/dir"));

	try("outside", open("/work/../secret.txt", O_RDONLY));
	try("through a link", open("/work/out/secret.txt", O_RDONLY));
	try("a link itself", open("/work/secretlink", O_RDONLY));
	try("not given", open("/etc/passwd", O_RDONLY));
	try("missing", open("/work/none", O_RDONLY));
	try("a folder as a file", open("/work", O_WRONLY));

	struct timespec before, after, nap = {0, 20000000};
	clock_gettime(CLOCK_MONOTONIC, &before);
	nanosleep(&nap, NULL);
	clock_gettime(CLOCK_MONOTONIC, &after);
	long long took = (after.tv_sec - before.tv_sec) * 1000000000LL + after.tv_nsec - before.tv_nsec;
	printf("slept %d year %d\n", took >= 19000000 && took < 2000000000, time(NULL) > 1700000000);
	unsigned char r[16] = {0};
	getentropy(r, sizeof r);
	int any = 0;
	for (int i = 0; i < 16; i++) any |= r[i];
	printf("random %d\n", any != 0);
	return 3;
}
