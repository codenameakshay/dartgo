import 'a.dart' show readOnly, readWrite, writeOnly, variable, A;

void f() {
  print(readOnly);
  readWrite = readWrite;
  writeOnly = 0;
  variable++;
  print(A);
}
