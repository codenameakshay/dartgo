void f(List<String> x) {
  var y = ['a']..addAll(1 == 2 ? x : const []);
}
