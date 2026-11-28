void f(Set<int> set) {
  set.singleWhere((e) => e.isEven, orElse: null);
}
