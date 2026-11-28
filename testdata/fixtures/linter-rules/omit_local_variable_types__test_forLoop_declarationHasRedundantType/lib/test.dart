class C {
  late C next;
}
void f(C head) {
  for (C node = head; ; node = node.next) {}
}
