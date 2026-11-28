void f(List<List<List<String>>> lists) {
  final lists2 = lists..first.forEach((list) {
    list.add('y');
  });
}
