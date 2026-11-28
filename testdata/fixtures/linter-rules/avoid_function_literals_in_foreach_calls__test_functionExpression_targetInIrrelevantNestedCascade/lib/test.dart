void f(List<List<List<String>>> lists) {
  final lists2 = lists..forEach((list) {
    list.forEach((item) {
      print(item);
    });
  });
}
