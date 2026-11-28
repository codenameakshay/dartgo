import 'dart:ffi';
@Native<double Function(IntPtr)>()
external double nonFfiReturnType(int v);
