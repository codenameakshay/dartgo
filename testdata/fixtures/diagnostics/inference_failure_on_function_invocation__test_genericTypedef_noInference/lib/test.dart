typedef Fn = void Function<T>();
void g(Fn fn) {
  fn();
}
