void f<F extends void Function()>(F o) {
  if (o case F(call: var call)) {}
}
