// @dart = 3.10
void f(List<String> list) {
  list.where((final e) => ((a) => e.contains(a))(e));
}
