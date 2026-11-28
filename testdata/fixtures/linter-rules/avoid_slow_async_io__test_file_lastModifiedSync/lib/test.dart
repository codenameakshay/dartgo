import 'dart:io';
void f(File file) async {
  file.lastModifiedSync();
}
