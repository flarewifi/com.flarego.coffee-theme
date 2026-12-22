package handlers

import (
	"errors"
	"net/http"
	"strings"

	sdkapi "sdk/api"
)

// voucherCodeField is the form field name for the coffee-theme's own voucher
// input. It is intentionally distinct from the wifi-hotspot plugin's field —
// this redemption path is owned by the theme.
const voucherCodeField = "voucher_code"

// PortalVoucherCtrl redeems a voucher code entered directly on the coffee-theme
// portal, independently of the wifi-hotspot plugin's voucher page. The core
// Vouchers API looks up codes globally (not per-plugin), so this activates the
// same real vouchers, then connects the device. Feedback is shown via the
// standard portal flash (rendered by the core's Scripts() injection).
func PortalVoucherCtrl(api sdkapi.IPluginApi) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		res := api.Http().Response()
		ctx := r.Context()

		if err := r.ParseForm(); err != nil {
			res.FlashMsg(w, r, api.Translate("error", "Invalid voucher code"), sdkapi.FlashMsgError)
			res.RedirectToPortal(w, r)
			return
		}

		// Voucher codes are case-insensitive; normalize to uppercase.
		code := strings.ToUpper(strings.TrimSpace(r.FormValue(voucherCodeField)))
		if code == "" {
			res.FlashMsg(w, r, api.Translate("error", "Please enter a voucher code"), sdkapi.FlashMsgError)
			res.RedirectToPortal(w, r)
			return
		}

		clnt, err := api.Http().GetClientDevice(r)
		if err != nil {
			res.FlashMsg(w, r, api.Translate("error", "Unable to identify your device"), sdkapi.FlashMsgError)
			res.RedirectToPortal(w, r)
			return
		}

		voucher, err := api.Vouchers().FindByCode(ctx, code)
		if err != nil {
			if errors.Is(err, sdkapi.ErrVoucherTooManyTries) {
				res.FlashMsg(w, r, api.Translate("error", "Too many wrong codes. Please wait 15 minutes and try again."), sdkapi.FlashMsgError)
				res.RedirectToPortal(w, r)
				return
			}
			// A used code -- a used single-use one, or a shareable whose shared
			// session is full, ended or expired -- surfaces as already activated;
			// an unknown or mistyped code reads as not found.
			msg := api.Translate("error", "Voucher code not found")
			if errors.Is(err, sdkapi.ErrVoucherAlreadyActivated) {
				msg = api.Translate("error", "This voucher has already been used")
			}
			res.FlashMsg(w, r, msg, sdkapi.FlashMsgError)
			res.RedirectToPortal(w, r)
			return
		}

		if _, err := api.Vouchers().Activate(ctx, sdkapi.ActivateVoucherParams{ID: voucher.ID(), Device: clnt}); err != nil {
			var refused *sdkapi.VoucherRefusedError
			if errors.As(err, &refused) && refused.Reason != "" {
				res.FlashMsg(w, r, refused.Reason, sdkapi.FlashMsgError)
				res.RedirectToPortal(w, r)
				return
			}
			// A lost claim race reads as already used, not a failure to apply.
			if errors.Is(err, sdkapi.ErrVoucherAlreadyActivated) {
				res.FlashMsg(w, r, api.Translate("error", "This voucher has already been used"), sdkapi.FlashMsgError)
			} else if errors.Is(err, sdkapi.ErrVoucherNotGrantable) {
				// Its stored time, data amount or end date cannot be granted as it is;
				// that is the machine owner's data to correct, not a retry.
				api.Logger().Error("coffee-theme: voucher activation failed: " + err.Error())
				res.FlashMsg(w, r, api.Translate("error", "This voucher code can't be used as it is set up. Ask the machine owner to correct its time, data amount or end date."), sdkapi.FlashMsgError)
			} else {
				api.Logger().Error("coffee-theme: voucher activation failed: " + err.Error())
				res.FlashMsg(w, r, api.Translate("error", "Unable to apply voucher. Please try again"), sdkapi.FlashMsgError)
			}
			res.RedirectToPortal(w, r)
			return
		}

		// Activation only adds the session; grant internet if not already on.
		if !clnt.Session().IsConnected() {
			if err := clnt.Session().Connect(ctx, api.Translate("info", "Connected via voucher")); err != nil {
				api.Logger().Error("coffee-theme: connect after voucher failed: " + err.Error())
				res.FlashMsg(w, r, api.Translate("error", "Voucher applied, but connection failed. Please try again"), sdkapi.FlashMsgError)
				res.RedirectToPortal(w, r)
				return
			}
		}

		res.FlashMsg(w, r, api.Translate("success", "Voucher <% .code %> applied — enjoy your coffee & WiFi!", "code", code), sdkapi.FlashMsgSuccess)
		res.RedirectSuccess(w, r)
	}
}
