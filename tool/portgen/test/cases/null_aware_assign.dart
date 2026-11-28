class Node {
  int? value;
  Node? next;
  List<int> items = [];
  void bump() {}
}

void run(Node? a, Node b) {
  a?.value = 1;
  a?.next?.value = 2;
  b.next?.value = 3;
  a?.value ??= 4;
  var n = a?.value = 5;
  b.next?.bump();
  a
    ?..value = 6
    ..bump();
  var c = b.next
    ?..value = 7
    ..bump();
}
