typedef F<S> = S Function<T>(T x);

void f(F<int> a) {
  a<String>('hello');
}
