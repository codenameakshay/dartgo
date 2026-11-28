int f(int x) => x;

void test() {
  int Function(int) context;
  context = f; // 1
}
