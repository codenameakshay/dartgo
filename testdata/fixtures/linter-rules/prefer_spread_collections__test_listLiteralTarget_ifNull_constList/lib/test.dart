void f(List<String>? x) {
  var y = ['a']..addAll(x ?? const []);
}
