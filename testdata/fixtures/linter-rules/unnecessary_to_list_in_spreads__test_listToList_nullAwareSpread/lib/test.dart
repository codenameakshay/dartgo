void f(List<int>? p) {
  var x = [
    ...?p?.toList(),
  ];
}
