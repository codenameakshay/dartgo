void f(List<int> x) {
  for (@foo var (a) in x) {
    a;
  }
}

const foo = 0;
