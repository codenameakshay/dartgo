void f() {
  List<int> v;
  v[0] = (v = [1, 2])[1];
  v;
}
