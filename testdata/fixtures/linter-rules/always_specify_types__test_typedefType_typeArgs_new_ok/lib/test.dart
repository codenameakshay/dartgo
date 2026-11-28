class C<T> { }
typedef F<T> = C<T>;

f() {
  return F<int>();
}
