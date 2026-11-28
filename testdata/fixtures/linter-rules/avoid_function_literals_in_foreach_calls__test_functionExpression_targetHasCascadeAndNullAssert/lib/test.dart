class C {
  List<String>? items;
}

void f(C obj) {
  final result = obj..items!.forEach((s) {
    print(s);
  });
}
