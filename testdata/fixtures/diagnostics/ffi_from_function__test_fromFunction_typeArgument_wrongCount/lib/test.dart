import 'dart:ffi';
int f(int x) => x;
void main() {
  Pointer.fromFunction<Int32 Function(Int32), Int8>(f, 0);
}
