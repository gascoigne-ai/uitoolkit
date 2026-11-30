/*
 * Prints what the Go code of package x11 takes from the headers of libx11-dev:
 * offsets and sizes of the structs it reads and writes, and the constants it
 * uses. `make x11-layout` writes the sorted output to x11-layout.txt, which
 * layout_test.go holds Go to; CI fails when the two differ.
 */
#include <stddef.h>
#include <stdio.h>
#include <locale.h>
#include <X11/XKBlib.h>
#include <X11/Xlib.h>
#include <X11/Xutil.h>
#include <X11/Xatom.h>
#include <X11/cursorfont.h>

#define VALUE(name) printf("%s %ld\n", #name, (long)(name))
#define SIZE(type) printf("sizeof.%s %zu\n", #type, sizeof(type))
#define OFFSET(type, field) printf("%s.%s %zu\n", #type, #field, offsetof(type, field))

int main(void) {
	SIZE(long);
	SIZE(XEvent);
	SIZE(XSizeHints);
	SIZE(XSetWindowAttributes);
	SIZE(XIMCallback);
	OFFSET(XIMCallback, callback);

	OFFSET(XAnyEvent, type);
	OFFSET(XAnyEvent, window);
	OFFSET(XKeyEvent, time);
	OFFSET(XKeyEvent, state);
	OFFSET(XKeyEvent, keycode);
	OFFSET(XButtonEvent, button);
	OFFSET(XFocusChangeEvent, mode);
	OFFSET(XConfigureEvent, width);
	OFFSET(XConfigureEvent, height);
	OFFSET(XClientMessageEvent, message_type);
	OFFSET(XClientMessageEvent, format);
	OFFSET(XClientMessageEvent, data);
	OFFSET(XMappingEvent, request);
	OFFSET(XSizeHints, flags);
	OFFSET(XSizeHints, min_width);
	OFFSET(XSizeHints, min_height);
	OFFSET(XSizeHints, max_width);
	OFFSET(XSizeHints, max_height);
	OFFSET(XSetWindowAttributes, event_mask);

	VALUE(KeyPress);
	VALUE(KeyRelease);
	VALUE(ButtonPress);
	VALUE(ButtonRelease);
	VALUE(FocusIn);
	VALUE(FocusOut);
	VALUE(DestroyNotify);
	VALUE(UnmapNotify);
	VALUE(MapNotify);
	VALUE(ConfigureNotify);
	VALUE(ClientMessage);
	VALUE(MappingNotify);
	VALUE(MappingKeyboard);
	VALUE(XkbUseCoreKbd);
	VALUE(XkbNewKeyboardNotifyMask);
	VALUE(XkbMapNotifyMask);
	VALUE(NotifyNormal);
	VALUE(NotifyGrab);
	VALUE(NotifyUngrab);
	VALUE(ShiftMask);
	VALUE(ControlMask);
	VALUE(Mod1Mask);
	VALUE(KeyPressMask);
	VALUE(KeyReleaseMask);
	VALUE(ButtonPressMask);
	VALUE(ButtonReleaseMask);
	VALUE(ExposureMask);
	VALUE(StructureNotifyMask);
	VALUE(FocusChangeMask);
	VALUE(CWEventMask);
	VALUE(InputOutput);
	VALUE(PMinSize);
	VALUE(PMaxSize);
	VALUE(PropModeReplace);
	VALUE(XA_CARDINAL);
	VALUE(XA_STRING);
	VALUE(XA_WM_CLASS);
	VALUE(QueuedAfterReading);
	VALUE(XBufferOverflow);
	VALUE(XLookupChars);
	VALUE(XLookupBoth);
	VALUE(XIMPreeditNothing);
	VALUE(XIMStatusNothing);
	VALUE(LC_CTYPE);
	VALUE(XC_left_ptr);
	VALUE(XC_sb_h_double_arrow);
	VALUE(XC_sb_v_double_arrow);
	VALUE(XC_bottom_right_corner);
	VALUE(XC_bottom_left_corner);
	VALUE(XC_fleur);
	VALUE(XC_num_glyphs);
	return 0;
}
