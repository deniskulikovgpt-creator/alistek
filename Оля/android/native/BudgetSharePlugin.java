package ru.moybudget.app;
import android.content.Intent;
import android.net.Uri;
import android.util.Base64;
import com.getcapacitor.JSObject;
import com.getcapacitor.Plugin;
import com.getcapacitor.PluginCall;
import com.getcapacitor.PluginMethod;
import com.getcapacitor.annotation.CapacitorPlugin;
import java.io.InputStream;
import java.io.ByteArrayOutputStream;
@CapacitorPlugin(name="BudgetShare")
public class BudgetSharePlugin extends Plugin {
 @PluginMethod public void openExternal(PluginCall call) {
  String url=call.getString("url","");
  try { Uri uri=Uri.parse(url); if(!"https".equalsIgnoreCase(uri.getScheme())&&!"http".equalsIgnoreCase(uri.getScheme())){call.reject("Недопустимая ссылка");return;}
   getActivity().runOnUiThread(()->{try{getActivity().startActivity(new Intent(Intent.ACTION_VIEW,uri));call.resolve();}catch(Exception e){call.reject("Не удалось открыть ссылку");}});
  } catch(Exception e){call.reject("Недопустимая ссылка");}
 }
 @PluginMethod public void take(PluginCall call) {
  getActivity().runOnUiThread(() -> {
   JSObject out=new JSObject(); Intent i=getActivity().getIntent();
   if(i==null || !Intent.ACTION_SEND.equals(i.getAction())) { call.resolve(out);return; }
   getActivity().setIntent(new Intent(getActivity(),MainActivity.class));
   try {
    String type=i.getType();
    if(type!=null&&type.startsWith("image/")) {
     Uri uri=i.getParcelableExtra(Intent.EXTRA_STREAM);
     if(uri==null||!"content".equals(uri.getScheme())) throw new Exception("Недоступное изображение");
     final int limit=8*1024*1024;
     try(InputStream in=getContext().getContentResolver().openInputStream(uri);ByteArrayOutputStream buf=new ByteArrayOutputStream()) {
      if(in==null)throw new Exception("Не удалось открыть изображение");
      byte[] chunk=new byte[16384];int n;while((n=in.read(chunk))!=-1){if(buf.size()+n>limit)throw new Exception("Скриншот больше 8 МБ");buf.write(chunk,0,n);}
      String mime=getContext().getContentResolver().getType(uri);if(mime==null||!mime.matches("image/(png|jpeg|webp|gif|bmp)"))throw new Exception("Поддерживаются обычные изображения PNG, JPEG, WEBP");
      out.put("image","data:"+mime+";base64,"+Base64.encodeToString(buf.toByteArray(),Base64.NO_WRAP));
     }
    }else if(type!=null&&type.startsWith("text/")) { CharSequence t=i.getCharSequenceExtra(Intent.EXTRA_TEXT);if(t!=null)out.put("text",t.subSequence(0,Math.min(t.length(),20000)).toString()); }
   }catch(Exception e){out.put("error","Не удалось импортировать: "+e.getMessage());}call.resolve(out);
  });
 }
}