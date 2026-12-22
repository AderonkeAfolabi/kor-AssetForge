import { useState, useEffect } from 'react';
import ReactNativeBiometrics from 'react-native-biometrics';

// Core of #491 (Face ID / Touch ID / fingerprint gate): availability check
// plus authenticate() with allowDeviceCredentials as the PIN/passcode
// fallback. Already wired into App.tsx and WalletScreen.tsx for wallet-op
// gating. Not covered here: an explicit settings enable/disable toggle and
// persisting that preference in secure storage (acceptance criteria still
// open), and physical-device verification (can't be done from this
// environment).

interface BiometricsHook {
  isBiometricAvailable: boolean;
  isLoading: boolean;
  authenticate: () => Promise<boolean>;
  initBiometrics: () => Promise<void>;
}

export const useBiometrics = (): BiometricsHook => {
  const [isBiometricAvailable, setIsBiometricAvailable] = useState(false);
  const [isLoading, setIsLoading] = useState(false);

  const rnBiometrics = new ReactNativeBiometrics({
    allowDeviceCredentials: true,
  });

  const initBiometrics = async () => {
    try {
      const biometryType = await rnBiometrics.isSensorAvailable();
      setIsBiometricAvailable(!!biometryType);
    } catch (error) {
      setIsBiometricAvailable(false);
    }
  };

  const authenticate = async (): Promise<boolean> => {
    setIsLoading(true);
    try {
      const { success } = await rnBiometrics.simplePrompt({
        promptMessage: 'Authenticate to continue',
        fallbackPromptMessage: 'Use biometric or passcode',
      });
      return success;
    } catch (error) {
      return false;
    } finally {
      setIsLoading(false);
    }
  };

  useEffect(() => {
    initBiometrics();
  }, []);

  return {
    isBiometricAvailable,
    isLoading,
    authenticate,
    initBiometrics,
  };
};
