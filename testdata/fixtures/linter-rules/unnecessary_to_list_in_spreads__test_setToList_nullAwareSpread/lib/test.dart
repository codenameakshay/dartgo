void f(Set<int>? p) {
  var x = [
    ...?p?.toList(),
  ];
}
