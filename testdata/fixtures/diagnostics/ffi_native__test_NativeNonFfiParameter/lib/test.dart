import 'dart:ffi';
@Native<IntPtr Function(int)>()
external int nonFfiParameter(int v);
