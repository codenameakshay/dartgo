void f(List<int> list) {
  list.firstWhere((e) => e.isEven, orElse: null);
}
