T id<T>(T value) => value;
class A {
  T Function<T>(T) get callback => id;
}
void f(A a) {
  a..callback(0).isEven;
}
