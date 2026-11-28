void f<R extends ({int value})>(R o) {
  if (o case R(value: var value)) {}
}
