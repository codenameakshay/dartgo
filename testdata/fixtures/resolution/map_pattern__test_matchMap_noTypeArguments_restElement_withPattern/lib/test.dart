void f(Map<int, String> x) {
  if (x case {0: '', ...var rest}) {}
}
