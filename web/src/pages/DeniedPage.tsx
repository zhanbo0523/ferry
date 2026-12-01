export default function DeniedPage() {
  return (
    <div className="center-page">
      <div className="card">
        <h2>当前设备无权访问</h2>
        <p className="lead">
          这台设备已被主机禁止。你不能浏览、上传或下载共享文件。如果这是误操作，请联系主机在设备列表中恢复此设备。
        </p>
      </div>
    </div>
  );
}
