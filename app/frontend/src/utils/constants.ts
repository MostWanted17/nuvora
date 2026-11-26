const name: string = window.NUVORA.Name || "NUVORA";
const disableExternal: boolean = window.NUVORA.DisableExternal;
const disableUsedPercentage: boolean = window.NUVORA.DisableUsedPercentage;
const baseURL: string = window.NUVORA.BaseURL;
const staticURL: string = window.NUVORA.StaticURL;
const recaptcha: string = window.NUVORA.ReCaptcha;
const recaptchaKey: string = window.NUVORA.ReCaptchaKey;
const signup: boolean = window.NUVORA.Signup;
const version: string = window.NUVORA.Version;
const logoURL = `${staticURL}/img/logo.svg`;
const noAuth: boolean = window.NUVORA.NoAuth;
const authMethod = window.NUVORA.AuthMethod;
const logoutPage: string = window.NUVORA.LogoutPage;
const loginPage: boolean = window.NUVORA.LoginPage;
const theme: UserTheme = window.NUVORA.Theme;
const enableThumbs: boolean = window.NUVORA.EnableThumbs;
const resizePreview: boolean = window.NUVORA.ResizePreview;
const enableExec: boolean = window.NUVORA.EnableExec;
const tusSettings = window.NUVORA.TusSettings;
const origin = window.location.origin;
const tusEndpoint = `/api/tus`;
const hideLoginButton = window.NUVORA.HideLoginButton;

export {
  name,
  disableExternal,
  disableUsedPercentage,
  baseURL,
  logoURL,
  recaptcha,
  recaptchaKey,
  signup,
  version,
  noAuth,
  authMethod,
  logoutPage,
  loginPage,
  theme,
  enableThumbs,
  resizePreview,
  enableExec,
  tusSettings,
  origin,
  tusEndpoint,
  hideLoginButton,
};
