class C {
  T m<T>(T value) => value;
}

int f(C? c) {
  return (c?.m<int>).call(0);
}
