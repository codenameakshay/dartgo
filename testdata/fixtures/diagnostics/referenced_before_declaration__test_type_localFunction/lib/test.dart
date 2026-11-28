void testTypeRef() {
  String s = '';
  int String(int x) => x + 1;
  print(s + String);
}
