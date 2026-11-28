const foo = 42;
void f(List<int> list) {
  for (@foo var x in list) {
    x;
  }
}
