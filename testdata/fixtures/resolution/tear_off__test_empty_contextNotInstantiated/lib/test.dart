T f<T>(T x) => x;

void test() {
  U Function<U>(U) context;
  context = f; // 1
}
