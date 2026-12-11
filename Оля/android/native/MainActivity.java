package ru.moybudget.app;
import android.content.Intent;
import android.os.Bundle;
import com.getcapacitor.BridgeActivity;
public class MainActivity extends BridgeActivity {
 @Override public void onCreate(Bundle state) { registerPlugin(BudgetSharePlugin.class); super.onCreate(state); }
 @Override protected void onNewIntent(Intent intent) { super.onNewIntent(intent); setIntent(intent); }
}