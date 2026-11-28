class C<T> { }
typedef F<T> = C<T>;

void f() {
  F<int> f = throw '';
}
