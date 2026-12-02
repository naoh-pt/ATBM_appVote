import java.security.KeyFactory;
import java.security.SecureRandom;
import java.security.Signature;
import java.security.spec.MGF1ParameterSpec;
import java.security.spec.PSSParameterSpec;
import java.security.spec.X509EncodedKeySpec;
import java.util.Arrays;
import java.util.Base64;
import javax.crypto.Cipher;
import javax.crypto.spec.GCMParameterSpec;
import javax.crypto.spec.OAEPParameterSpec;
import javax.crypto.spec.PSource;
import javax.crypto.spec.SecretKeySpec;

public final class AndroidProbe {
    public static void main(String[] args) throws Exception {
        var publicKey = KeyFactory.getInstance("RSA").generatePublic(
            new X509EncodedKeySpec(Base64.getDecoder().decode(args[1]))
        );
        if (args[0].equals("verify")) {
            var signature = Signature.getInstance("SHA384withRSA/PSS");
            signature.setParameter(new PSSParameterSpec("SHA-384", "MGF1",
                MGF1ParameterSpec.SHA384, 48, 1));
            signature.initVerify(publicKey);
            signature.update(Base64.getDecoder().decode(args[2]));
            System.out.println(signature.verify(Base64.getDecoder().decode(args[3])));
            return;
        }

        var random = new SecureRandom();
        var key = new byte[32];
        var iv = new byte[12];
        random.nextBytes(key);
        random.nextBytes(iv);
        try {
            var gcm = Cipher.getInstance("AES/GCM/NoPadding");
            gcm.init(Cipher.ENCRYPT_MODE, new SecretKeySpec(key, "AES"),
                new GCMParameterSpec(128, iv));
            gcm.updateAAD(Base64.getDecoder().decode(args[2]));
            byte[] sealed = gcm.doFinal(Base64.getDecoder().decode(args[3]));
            var oaep = Cipher.getInstance("RSA/ECB/OAEPPadding");
            var mgf = args[0].equals("encrypt-mgf1-sha1")
                ? MGF1ParameterSpec.SHA1 : MGF1ParameterSpec.SHA256;
            oaep.init(Cipher.ENCRYPT_MODE, publicKey, new OAEPParameterSpec(
                "SHA-256", "MGF1", mgf, PSource.PSpecified.DEFAULT));
            var encoder = Base64.getEncoder();
            System.out.println(encoder.encodeToString(oaep.doFinal(key)));
            System.out.println(encoder.encodeToString(iv));
            System.out.println(encoder.encodeToString(sealed));
        } finally {
            Arrays.fill(key, (byte) 0);
        }
    }
}
