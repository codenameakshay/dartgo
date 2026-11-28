void f(Type t, Object o) {
  switch (switch(o) {_ => t}) {
    case const (int):
      break;
    default:
      break;
  }
}
